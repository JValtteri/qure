package state

import (
	"fmt"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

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
	hashedFingerprint crypt.Hash,
	size int,
	eventID crypt.ID,
	timeslot utils.Epoch,
	reservationID crypt.ID, // If ID is given, attempt to modify the reservation
) model.ReservationView {
	if !isValidSize(size) {
		return createErrorResponse(fmt.Errorf("invalid size: '%v'", size))
	}

	unlock := lockReservationState()
	defer unlock()

	isNewReservation := reservationID == ""
	if !isNewReservation {
		if _, found := reservations.ByID[reservationID]; !found {
			return createErrorResponse(fmt.Errorf("Invalid reservation ID: '%v'", reservationID))
		}
	}

	client, err := resumeSessionForReservationLocked(sessionKey, fingerprint, !isNewReservation)
	if err != nil && !isNewReservation {
		return createErrorResponse(fmt.Errorf("couldn't validate session: %v", err))
	}
	if err != nil || client == nil {
		client, sessionKey, err = newTempClientForReservationLocked(email, hashedFingerprint)
		if err != nil {
			return createErrorResponse(fmt.Errorf("error creating a reservation: %v", err))
		}
	}

	reservation, err := newReservationObjectLocked(client, eventID, timeslot, size)
	if err != nil {
		return createErrorResponse(fmt.Errorf("error creating a reservation: %v", err))
	}

	if isNewReservation {
		reservation.Id, err = uniqueReservationIDLocked(10)
		if err != nil {
			return createErrorResponse(fmt.Errorf("error creating a reservation: %v", err))
		}
	} else {
		reservation.Id = reservationID
	}

	if isNewReservation {
		err = reservation.RegisterLocked(&reservations, &clients)
	} else {
		err = reservation.AmendLocked(&reservations, &clients)
	}
	if err != nil {
		reservation.Error = fmt.Sprint(err)
	}

	// An anonymous reservation can log in using its reservation ID as password.
	// This happens in the same transaction that creates or amends the booking.
	if isTempClient(client) {
		client.Password = crypt.GenerateHash(crypt.Key(reservation.Id))
	}

	reservation.Session = sessionKey // Sent when a session is created simultaneously
	return model.NewReservationView(reservation)
}

func CancelReservation(sessionKey crypt.Key,
	email string,
	fingerprint string,
	hashedFingerprint crypt.Hash,
	size int,
	eventID crypt.ID,
	timeslot utils.Epoch,
	reservationID crypt.ID, // If ID is given, attempt to modify the reservation
) model.ReservationView {
	if reservationID == "" {
		return model.ReservationView{Error: fmt.Sprintln("Missing reservation ID")}
	}
	// Cancel keeps the same request shape as reserve; these inputs are unused.
	_ = email
	_ = hashedFingerprint

	unlock := lockReservationState()
	defer unlock()

	if _, found := reservations.ByID[reservationID]; !found {
		return createErrorResponse(fmt.Errorf("Invalid reservation ID: '%v'", reservationID))
	}

	client, err := resumeSessionForReservationLocked(sessionKey, fingerprint, true)
	if err != nil {
		return createErrorResponse(fmt.Errorf("couldn't validate session: %v", err))
	}

	reservation, err := newReservationObjectLocked(client, eventID, timeslot, size)
	if err != nil {
		return createErrorResponse(fmt.Errorf("error creating a reservation: %v", err))
	}
	reservation.Id = reservationID

	if err := reservation.CancelLocked(&reservations, &clients); err != nil {
		reservation.Error = fmt.Sprint(err)
	}
	reservation.Session = sessionKey
	return model.NewReservationView(reservation)
}

func isValidSize(size int) bool {
	return size >= 1
}

func createErrorResponse(err error) model.ReservationView {
	return model.ReservationView{Error: fmt.Sprintf("%v", err)}
}

// resumeSessionForReservationLocked resumes a session while the client lock is
// held. When required is false a missing session means the caller may create a
// temporary client, so no error is returned for a missing key.
func resumeSessionForReservationLocked(sessionKey crypt.Key, fingerprint string, required bool) (*model.Client, error) {
	client, found := clients.BySession[sessionKey]
	if !found {
		if required {
			return nil, fmt.Errorf("no session matching key found: %v", sessionKey)
		}
		return nil, nil
	}

	if c.GetConfig().EXTRA_STRICT_SESSIONS {
		session, found := client.Sessions[sessionKey]
		if !found || !crypt.CompareToHash(fingerprint, session.Fingerprint) {
			delete(client.Sessions, sessionKey)
			delete(clients.BySession, sessionKey)
			return client, fmt.Errorf("fingerprint doesn't match stored fingerprint")
		}
	}
	cullExpiredSessionsLocked(client)
	return client, nil
}

func cullExpiredSessionsLocked(client *model.Client) {
	now := utils.EpochNow()
	for key, session := range client.Sessions {
		if now >= session.ExpiresDt {
			delete(client.Sessions, key)
			delete(clients.BySession, key)
		}
	}
}

// newTempClientForReservationLocked inserts a temporary client and its first
// session while the client lock is held. Uniqueness checks happen inside the
// same critical section as the insert.
func newTempClientForReservationLocked(email string, hashedFingerprint crypt.Hash) (*model.Client, crypt.Key, error) {
	client, sessionKey, err := newClientWithSessionLocked("guest", email, crypt.Key(""), true, hashedFingerprint)
	if err != nil {
		return nil, "", fmt.Errorf("error creating temporary client for reservation: %v", err)
	}
	return client, sessionKey, nil
}

func uniqueClientIDLocked() (crypt.ID, error) {
	var id crypt.ID
	for i := 0; i < 5; i++ {
		candidate, err := crypt.CreateKey(&id, 16)
		if err != nil {
			continue
		}
		if _, exists := clients.ByID[candidate]; !exists {
			return candidate, nil
		}
	}
	return id, fmt.Errorf("failed to generate unique client ID")
}

func uniqueTempEmailLocked() (string, error) {
	var email string
	for i := 0; i < 5; i++ {
		candidate, err := crypt.CreateKey(&email, 16)
		if err != nil {
			continue
		}
		if _, exists := clients.ByEmail[candidate]; !exists {
			return candidate, nil
		}
	}
	return email, fmt.Errorf("failed to generate unique temporary client email")
}

func uniqueSessionKeyLocked() (crypt.Key, error) {
	var key crypt.Key
	for i := 0; i < 5; i++ {
		candidate, err := crypt.CreateKey(&key, c.GetConfig().SESSION_KEY_LENGTH)
		if err != nil {
			continue
		}
		if _, exists := clients.BySession[candidate]; !exists {
			return candidate, nil
		}
	}
	return key, fmt.Errorf("failed to generate unique session key")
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

func isTempClient(client *model.Client) bool {
	return client.IsTemporary
}

// newReservationObjectLocked requires the event lock. It keeps the stored
// event's timeslot map as the target for the locked mutation helpers.
func newReservationObjectLocked(
	client *model.Client,
	eventID crypt.ID,
	timeslot utils.Epoch,
	size int,
) (model.Reservation, error) {
	event, ok := events[eventID] // Reservations are allowed to target draft events
	if !ok {
		return model.Reservation{}, fmt.Errorf("event doesn't exist: %v", eventID)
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
		Expiration: timeslot + c.GetConfig().RESERVATION_OVERTIME,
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
			views = append(views, model.NewReservationView(current))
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
	return model.NewReservationView(res), true
}
