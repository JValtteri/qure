package state

import (
	"errors"
	"fmt"
	"log"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// ErrReservationNotFound marks a reservation ID that matches no reservation.
var ErrReservationNotFound = errors.New("reservation doesn't exist")

// lockReservationState takes every lock a reservation transaction needs, in
// the one fixed order: event, reservation, client. The returned function
// releases them in reverse order. Callers must not call locking state helpers
// while holding these locks.
func lockReservationState() func() {
	return lockAllStateWrite()
}

// lockReservationRead takes the reservation and client read locks in the fixed
// order, so reservation-view getters share one snapshot and one preamble.
func lockReservationRead() func() {
	reservationsMu.RLock()
	clientsMu.RLock()
	return func() {
		clientsMu.RUnlock()
		reservationsMu.RUnlock()
	}
}

// MakeReservation is a single locked transaction: session or temporary client,
// ID generation, capacity/queue update and reply all come from one snapshot.
func MakeReservation(
	sessionKey crypt.Key,
	email string,
	fingerprint string,
	hashedFingerprint crypt.FingerprintHash,
	size int,
	eventID crypt.ID,
	timeslot utils.Epoch,
	reservationID crypt.ID, // If ID is given, attempt to modify the reservation
) model.ReservationView {
	if !isValidSize(size) {
		return createErrorResponse(errcode.InvalidSize, fmt.Errorf("invalid size: '%v'", size))
	}

	unlock := lockReservationState()
	defer unlock()

	if reservationID != "" {
		return amendOwnReservationLocked(sessionKey, fingerprint, size, eventID, timeslot, reservationID)
	}

	client, err := authenticateSessionLocked(sessionKey, fingerprint)
	if errors.Is(err, crypt.ErrBusy) {
		// Don't fall back to an anonymous booking for a session that could
		// not be checked.
		return busyReservationResponse(err)
	}
	loggedIn := err == nil && client != nil
	// Only staff and admins may book a draft event. Everyone else gets the
	// missing-event error, before any temporary client is created, so a
	// draft's ID is not revealed.
	if _, found := getEventLocked(eventID, loggedIn && client.IsStaff()); !found {
		return createReservationErrorResponse(
			fmt.Errorf("error creating a reservation: %w: %v", ErrEventNotFound, eventID))
	}
	// Checked before any temporary client is created; a new one holds no seats.
	var booker *model.Client
	if loggedIn {
		booker = client
	}
	if refused := seatLimitErrorLocked(booker, "", size); refused != nil {
		return *refused
	}
	createdTempClient := false
	if !loggedIn {
		client, sessionKey, err = newTempClientForReservationLocked(email, hashedFingerprint)
		if err != nil {
			// An email that already has an account fails like any other
			// temporary client failure, so the reply doesn't confirm it.
			log.Printf("error creating a reservation: %v\n", err)
			return createErrorResponse(errcode.ReservationFailed, errors.New("error creating a reservation"))
		}
		createdTempClient = true
	}
	// A temporary client exists only to hold this reservation: if the
	// reservation fails, remove it (and its session) in the same transaction,
	// so the email stays free for the next attempt.
	discardTempClient := func() {
		if createdTempClient {
			removeClientLocked(client)
		}
	}

	reservation, err := newReservationObjectLocked(client, eventID, timeslot, size)
	if err != nil {
		discardTempClient()
		return createReservationErrorResponse(fmt.Errorf("error creating a reservation: %w", err))
	}

	reservation.Id, err = uniqueReservationIDLocked(10)
	if err != nil {
		discardTempClient()
		return createErrorResponse(errcode.ServerError, fmt.Errorf("error creating a reservation: %v", err))
	}

	var errorCode string
	if err := reservation.RegisterLocked(&reservations, &clients); err != nil {
		reservation.Error = fmt.Sprint(err)
		errorCode = reservationErrorCode(err)
		if createdTempClient {
			discardTempClient()
			view := newReservationView(reservation)
			view.ErrorCode = errorCode
			return view // no Session: it belonged to the removed client
		}
	}

	// An anonymous reservation can log in using its reservation ID as password.
	// This happens in the same transaction that creates the temporary client,
	// and only then: a later booking in the same session must not overwrite a
	// password the booker chose.
	if createdTempClient {
		passwordHash, err := crypt.GenerateHash(crypt.Key(reservation.Id))
		if err != nil {
			// Without a password the booker could never sign in again, so
			// undo the booking instead of keeping it.
			discardTempClient()
			return busyReservationResponse(err)
		}
		client.Password = passwordHash
	}

	reservation.Session = sessionKey // Sent when a session is created simultaneously
	view := newReservationView(reservation)
	view.ErrorCode = errorCode
	return view
}

// amendOwnReservationLocked changes the session client's own reservation. It
// requires the reservation state write locks. The session is checked before
// the ID is looked up, and the change is built from the stored reservation's
// event, never from request fields. A different timeslot of the same event
// moves the reservation there (see moveOwnReservationLocked); otherwise only
// the size changes.
func amendOwnReservationLocked(
	sessionKey crypt.Key,
	fingerprint string,
	size int,
	eventID crypt.ID,
	timeslot utils.Epoch,
	reservationID crypt.ID,
) model.ReservationView {
	client, err := authenticateSessionLocked(sessionKey, fingerprint)
	if err != nil {
		return createErrorResponse(errcode.SessionInvalid, fmt.Errorf("couldn't validate session: %v", err))
	}
	stored, err := ownStoredReservationLocked(client, reservationID, eventID)
	if err != nil {
		return createReservationErrorResponse(err)
	}
	if timeslot != 0 && timeslot != stored.Timeslot {
		return moveOwnReservationLocked(client, sessionKey, reservationID, stored, timeslot, size)
	}
	reservation, err := storedReservationObjectLocked(client, reservationID, stored, size)
	if err != nil {
		return createReservationErrorResponse(err)
	}
	// Only an increase is checked: reducing is always allowed, even over a
	// limit that was lowered after the booking.
	if size > reservations.ByID[reservationID].Size {
		if refused := seatLimitErrorLocked(client, reservationID, size); refused != nil {
			return *refused
		}
	}
	var errorCode string
	if err := reservation.AmendLocked(&reservations, &clients); err != nil {
		reservation.Error = fmt.Sprint(err)
		errorCode = reservationErrorCode(err)
	}
	reservation.Session = sessionKey
	view := newReservationView(reservation)
	view.ErrorCode = errorCode
	return view
}

// moveOwnReservationLocked moves the client's reservation `stored` to another
// timeslot of its event, under the same ID, with the given size, in the
// caller's transaction. It requires the reservation state write locks. The
// target timeslot and the seat limit are checked before anything changes, so
// a refused move leaves both timeslots as they were.
func moveOwnReservationLocked(
	client *model.Client,
	sessionKey crypt.Key,
	reservationID crypt.ID,
	stored model.Reservation,
	timeslot utils.Epoch,
	size int,
) model.ReservationView {
	// Like an amend, only an increase is checked, and the moved seats are
	// left out of the count: they leave the old timeslot.
	if size > stored.Size {
		if refused := seatLimitErrorLocked(client, reservationID, size); refused != nil {
			return *refused
		}
	}
	reservation, err := storedReservationObjectLocked(client, reservationID, stored, size)
	if err != nil {
		return createReservationErrorResponse(err)
	}
	reservation.Timeslot = timeslot
	reservation.Expiration = reservationExpiry(timeslot)
	if err := reservation.MoveLocked(stored.Timeslot, &reservations, &clients); err != nil {
		return createReservationErrorResponse(fmt.Errorf("error moving a reservation: %w", err))
	}
	reservation.Session = sessionKey
	return newReservationView(reservation)
}

// CancelReservation removes the session client's own reservation and
// advances the queue, in one locked transaction.
func CancelReservation(sessionKey crypt.Key,
	fingerprint string,
	eventID crypt.ID,
	timeslot utils.Epoch,
	reservationID crypt.ID,
) model.ReservationView {
	unlock := lockReservationState()
	defer unlock()

	client, err := authenticateSessionLocked(sessionKey, fingerprint)
	if err != nil {
		return createErrorResponse(errcode.SessionInvalid, fmt.Errorf("couldn't validate session: %v", err))
	}
	reservation, err := ownReservationObjectLocked(client, reservationID, eventID, timeslot, 0)
	if err != nil {
		return createReservationErrorResponse(err)
	}

	var errorCode string
	if err := reservation.CancelLocked(&reservations, &clients); err != nil {
		reservation.Error = fmt.Sprint(err)
		errorCode = reservationErrorCode(err)
	}
	reservation.Session = sessionKey
	view := newReservationView(reservation)
	view.ErrorCode = errorCode
	return view
}

func isValidSize(size int) bool {
	return size >= 1
}

func createErrorResponse(code string, err error) model.ReservationView {
	return model.ReservationView{Error: fmt.Sprintf("%v", err), ErrorCode: code}
}

// busyReservationResponse is the errcode.ServerBusy response for a new
// reservation whose Argon2id work returned crypt.ErrBusy.
func busyReservationResponse(err error) model.ReservationView {
	return createErrorResponse(errcode.ServerBusy, fmt.Errorf("error creating a reservation: %w", err))
}

// createReservationErrorResponse picks the code from the wrapped cause.
func createReservationErrorResponse(err error) model.ReservationView {
	return createErrorResponse(reservationErrorCode(err), err)
}

// reservationErrorCode maps a failed reservation step to the code sent to clients.
func reservationErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrEventNotFound):
		return errcode.EventNotFound
	case errors.Is(err, ErrReservationNotFound):
		return errcode.ReservationNotFound
	case errors.Is(err, model.ErrNoChange):
		return errcode.NoChange
	case errors.Is(err, model.ErrInvalidSize):
		return errcode.InvalidSize
	case errors.Is(err, model.ErrTimeslotClosed):
		return errcode.TimeslotClosed
	case errors.Is(err, model.ErrInvalidReservation):
		return errcode.ReservationFailed
	}
	return errcode.ServerError
}

// newTempClientForReservationLocked inserts a temporary client and its first
// session while the client lock is held. Uniqueness checks happen inside the
// same critical section as the insert.
func newTempClientForReservationLocked(email string, hashedFingerprint crypt.FingerprintHash) (*model.Client, crypt.Key, error) {
	client, sessionKey, err := newClientWithSessionLocked("guest", email, crypt.Hash(""), true, hashedFingerprint)
	if err != nil {
		return nil, "", fmt.Errorf("error creating temporary client for reservation: %w", err)
	}
	return client, sessionKey, nil
}

// uniqueReservationIDLocked generates a human-readable ID inside the
// reservation critical section, so concurrent creates cannot collide.
func uniqueReservationIDLocked(length int) (crypt.ID, error) {
	return uniqueGeneratedValue("reservation ID",
		func() (crypt.ID, error) {
			var id crypt.ID
			return crypt.CreateHumanReadableKey(&id, length)
		},
		func(id crypt.ID) bool {
			_, exists := reservations.ByID[id]
			return exists
		},
	)
}

// newReservationObjectLocked requires the event lock. It keeps the stored
// event's timeslot map as the target for the locked mutation helpers.
func newReservationObjectLocked(
	client *model.Client,
	eventID crypt.ID,
	timeslot utils.Epoch,
	size int,
) (model.Reservation, error) {
	// Drafts are not filtered here: MakeReservation checks who may book a
	// draft, and existing reservations on a draft can still be amended.
	event, ok := events[eventID]
	if !ok {
		return model.Reservation{}, fmt.Errorf("%w: %v", ErrEventNotFound, eventID)
	}
	if client == nil {
		return model.Reservation{}, fmt.Errorf("error creating reservation: Client <nil>")
	}
	return model.Reservation{
		Id:         crypt.ID(""),
		Client:     client.Id,
		Size:       size,
		Confirmed:  0,
		Event:      &event,
		Timeslot:   timeslot,
		Expiration: reservationExpiry(timeslot),
	}, nil
}

func reservationsFor(userID crypt.ID) []*model.Reservation {
	client, found := GetClientByID(userID)
	if !found {
		return nil
	}
	return client.GetReservations()
}

func getReservationByIDLocked(reservationID crypt.ID) (model.Reservation, bool) {
	res, ok := reservations.ByID[reservationID]
	return res, ok
}

// removeReservationsMatchingLocked drops every matching reservation from the
// event timeslots, the reservation indexes and the owning clients. It requires
// the event, reservation and client write locks in that order.
func removeReservationsMatchingLocked(match func(model.Reservation) bool) {
	for id, stored := range reservations.ByID {
		if match(stored) {
			cancelStoredReservationLocked(id, stored)
		}
	}
}

// cancelStoredReservationLocked uses the cancel path so a deleted account
// advances the queue, then removes any index the cancel path could not reach.
func cancelStoredReservationLocked(id crypt.ID, stored model.Reservation) {
	if clients.ByID[stored.Client] == nil {
		deleteReservationIndexesLocked(id, stored)
		return
	}

	cancelled := stored
	cancelled.Id = id
	cancelled.Size = 0
	if stored.Event != nil {
		if event, ok := events[stored.Event.ID]; ok {
			cancelled.Event = &event
			err := cancelled.CancelLocked(&reservations, &clients)
			events[stored.Event.ID] = event
			if err == nil {
				deleteReservationIndexesLocked(id, stored)
				return
			}
		}
	}
	deleteReservationIndexesLocked(id, stored)
}

func deleteReservationIndexesLocked(id crypt.ID, stored model.Reservation) {
	delete(reservations.ByID, id)
	for email, indexed := range reservations.ByEmail {
		if indexed != nil && indexed.Id == id {
			delete(reservations.ByEmail, email)
		}
	}
	if clients.ByID[stored.Client] == nil {
		return
	}
	_ = clients.RemoveReservationLocked(stored.Client, &model.Reservation{Id: id})

	// The email index holds one reservation per client, so removing one of
	// several bookings must point it at the next surviving reservation.
	for _, remaining := range clients.ByID[stored.Client].Reservations {
		if remaining == nil || remaining.Id == id {
			continue
		}
		if current, found := reservations.ByID[remaining.Id]; found {
			indexed := current
			reservations.ByEmail[clients.ByID[stored.Client].Email] = &indexed
		}
	}
}

// getClientReservationViewsLocked reads the authoritative reservation records
// for a client. It requires the reservation and client locks to be held.
func getClientReservationViewsLocked(clientID crypt.ID) []model.ReservationView {
	client, found := getClientByIDLocked(clientID)
	if !found || client == nil {
		return nil
	}
	var views []model.ReservationView
	for _, stored := range client.Reservations {
		if stored == nil {
			continue
		}
		if current, found := reservations.ByID[stored.Id]; found {
			views = append(views, newReservationView(current))
		}
	}
	return views
}

// GetClientReservationViews returns small views of a client's reservations
// from one locked snapshot. Timeslot maps are never copied for replies.
func GetClientReservationViews(clientID crypt.ID) []model.ReservationView {
	defer lockReservationRead()()
	return getClientReservationViewsLocked(clientID)
}

// GetReservationViewsBySession resolves the session and returns small views
// of its client's reservations from one locked snapshot.
func GetReservationViewsBySession(sessionKey crypt.Key) []model.ReservationView {
	defer lockReservationRead()()
	client, found := getClientBySessionLocked(sessionKey)
	if !found || client == nil {
		return nil
	}
	return getClientReservationViewsLocked(client.Id)
}

// GetReservationView returns a small reservation view copy under the
// state-owned reservation lock.
func GetReservationView(reservationID crypt.ID) (model.ReservationView, bool) {
	reservationsMu.RLock()
	defer reservationsMu.RUnlock()
	res, ok := getReservationByIDLocked(reservationID)
	if !ok {
		return model.ReservationView{}, false
	}
	return newReservationView(res), true
}

// AdminAmendReservation is an ADMIN operation. Middleware must authenticate
// before calling it. It changes the size of a reservation on behalf of the
// client that owns it, in one locked transaction. The per-user seat limit
// does not apply to admin changes.
func AdminAmendReservation(reservationID crypt.ID, size int) model.ReservationView {
	if !isValidSize(size) {
		return createErrorResponse(errcode.InvalidSize, fmt.Errorf("invalid size: '%v'", size))
	}
	unlock := lockReservationState()
	defer unlock()

	reservation, err := ownersReservationObjectLocked(reservationID, size)
	if err != nil {
		return createReservationErrorResponse(err)
	}
	var errorCode string
	if err := reservation.AmendLocked(&reservations, &clients); err != nil {
		reservation.Error = fmt.Sprint(err)
		errorCode = reservationErrorCode(err)
	}
	view := newReservationView(reservation)
	view.ErrorCode = errorCode
	return view
}

// AdminCancelReservation is an ADMIN operation. Middleware must authenticate
// before calling it. It removes a reservation on behalf of the client that
// owns it and advances the queue, in one locked transaction.
func AdminCancelReservation(reservationID crypt.ID) model.ReservationView {
	unlock := lockReservationState()
	defer unlock()

	reservation, err := ownersReservationObjectLocked(reservationID, 0)
	if err != nil {
		return createReservationErrorResponse(err)
	}
	var errorCode string
	if err := reservation.CancelLocked(&reservations, &clients); err != nil {
		reservation.Error = fmt.Sprint(err)
		errorCode = reservationErrorCode(err)
	}
	view := newReservationView(reservation)
	view.ErrorCode = errorCode
	return view
}

// GetReservationOwnerEmail is an ADMIN operation. Middleware must authenticate
// and log the access before returning the address to anyone.
func GetReservationOwnerEmail(reservationID crypt.ID) (string, bool) {
	defer lockReservationRead()()
	stored, found := getReservationByIDLocked(reservationID)
	if !found {
		return "", false
	}
	client, found := getClientByIDLocked(stored.Client)
	if !found || client == nil {
		return "", false
	}
	return client.Email, true
}

// ownersReservationObjectLocked builds the change object for a stored
// reservation, acting as its owning client. It requires the reservation
// state write locks.
func ownersReservationObjectLocked(reservationID crypt.ID, size int) (model.Reservation, error) {
	stored, found := reservations.ByID[reservationID]
	if !found {
		return model.Reservation{}, fmt.Errorf("%w: invalid reservation ID: '%v'", ErrReservationNotFound, reservationID)
	}
	owner, found := getClientByIDLocked(stored.Client)
	if !found {
		return model.Reservation{}, fmt.Errorf("%w: reservation has no owner", model.ErrInvalidReservation)
	}
	return storedReservationObjectLocked(owner, reservationID, stored, size)
}

// ownReservationObjectLocked builds the change object for a reservation the
// client owns (see ownStoredReservationLocked). It requires the reservation
// state write locks. A requested timeslot (zero means not given) must match
// the stored reservation's.
func ownReservationObjectLocked(
	client *model.Client,
	reservationID crypt.ID,
	eventID crypt.ID,
	timeslot utils.Epoch,
	size int,
) (model.Reservation, error) {
	stored, err := ownStoredReservationLocked(client, reservationID, eventID)
	if err != nil {
		return model.Reservation{}, err
	}
	if timeslot != 0 && timeslot != stored.Timeslot {
		return model.Reservation{}, fmt.Errorf("%w: the reservation is for another timeslot", model.ErrInvalidReservation)
	}
	return storedReservationObjectLocked(client, reservationID, stored, size)
}

// ownStoredReservationLocked returns the stored reservation if the client owns
// it. It requires the reservation state locks. An unknown ID and another
// client's reservation get the same error, so the reply doesn't reveal
// whether the ID exists. A requested event (empty means not given) must match
// the stored reservation's.
func ownStoredReservationLocked(client *model.Client, reservationID crypt.ID, eventID crypt.ID) (model.Reservation, error) {
	stored, found := reservations.ByID[reservationID]
	if reservationID == "" || !found || client == nil || stored.Client != client.Id {
		return model.Reservation{}, ErrReservationNotFound
	}
	if stored.Event != nil && eventID != "" && eventID != stored.Event.ID {
		return model.Reservation{}, fmt.Errorf("%w: the reservation is for another event", model.ErrInvalidReservation)
	}
	return stored, nil
}

// storedReservationObjectLocked builds a change object that targets the
// stored reservation's own event and timeslot.
func storedReservationObjectLocked(
	owner *model.Client,
	reservationID crypt.ID,
	stored model.Reservation,
	size int,
) (model.Reservation, error) {
	if stored.Event == nil {
		return model.Reservation{}, fmt.Errorf("%w: reservation has no event", model.ErrInvalidReservation)
	}
	reservation, err := newReservationObjectLocked(owner, stored.Event.ID, stored.Timeslot, size)
	if err != nil {
		return model.Reservation{}, err
	}
	reservation.Id = reservationID
	return reservation, nil
}
