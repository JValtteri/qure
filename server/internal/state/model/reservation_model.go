package model

import (
	"errors"
	"fmt"
	"log"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

type Reservation struct {
	Id			crypt.ID
	Client		crypt.ID
	Size		int			// Party size
	Confirmed	int			// Reserved size
	Event		*Event
	Timeslot	utils.Epoch
	Expiration	utils.Epoch
	Session		crypt.Key	// Not stored, but sent as part of a response. Needed when a session is created simultaneously
	Error		string
}

var (
	// ErrInvalidReservation marks a reservation without a valid event, client or ID.
	ErrInvalidReservation = errors.New("invalid reservation (event/client)")
	// ErrNoChange marks an amend that leaves the reservation as it was.
	ErrNoChange = errors.New("No change")
	// ErrInvalidSize marks a size the action doesn't accept (cancel needs 0).
	ErrInvalidSize = errors.New("Invalid size")
	// ErrTimeslotClosed marks a booking or an increase in a timeslot with 0 seats.
	ErrTimeslotClosed = errors.New("timeslot is closed")
)

// RegisterLocked propagates a reservation or returns an error for not enough
// room. It implements partial reservations. The caller must hold the event,
// reservation and client locks in that order; this method takes no locks.
func (r *Reservation) RegisterLocked(reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return ErrInvalidReservation
	}

	timeslot := r.getTimeslot()
	if timeslot.isClosed() {
		return ErrTimeslotClosed
	}
	reserve, queue := calculateNewReservation(timeslot, r)
	r.updateTimeslotReservationsAndQueueLocked(reserve, queue, &timeslot, reservations, clients)
	r.Confirmed = reserve
	return reservations.UpdateLocked(*r, clients)
}

// AmendLocked changes an existing reservation. It takes no locks; see RegisterLocked.
func (r *Reservation) AmendLocked(reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return ErrInvalidReservation
	}
	oldReservation, err := r.getOldReservationLocked(reservations)
	if err != nil {
		return ErrInvalidReservation
	}

	// The change object carries the current event; the stored reservation's
	// event copy can predate an edit of the timeslot sizes.
	timeslot := r.getTimeslot()
	reserve, queue := r.calculateAmendedReservationLocked(reservations)
	if reserve == 0 && queue == 0 {
		return ErrNoChange
	}
	if timeslot.isClosed() && (reserve > 0 || queue > 0) {
		return ErrTimeslotClosed
	}
	r.updateTimeslotReservationsAndQueueLocked(reserve, queue, &timeslot, reservations, clients)
	r.Confirmed = oldReservation.Confirmed + reserve
	return reservations.UpdateLocked(*r, clients)
}

// MoveLocked moves an existing reservation to the timeslot in r.Timeslot,
// under the same ID and with the size in r.Size. It leaves the old timeslot
// `from` (advancing that queue) and registers again in the new one, confirmed
// or queued as a new booking would be. The target is checked before anything
// changes, so a refused move leaves both timeslots as they were. It takes no
// locks; see RegisterLocked.
func (r *Reservation) MoveLocked(from utils.Epoch, reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return ErrInvalidReservation
	}
	if _, err := r.getOldReservationLocked(reservations); err != nil {
		return ErrInvalidReservation
	}
	target, found := r.Event.Timeslots[r.Timeslot]
	if !found {
		return fmt.Errorf("%w: no such timeslot", ErrInvalidReservation)
	}
	if target.isClosed() {
		return ErrTimeslotClosed
	}
	old := r.Event.Timeslots[from]
	r.releaseSeatsLocked(from, &old, reservations, clients)
	return r.RegisterLocked(reservations, clients)
}

// CancelLocked removes a reservation and advances the queue. It takes no locks;
// see RegisterLocked.
func (r *Reservation) CancelLocked(reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return ErrInvalidReservation
	}
	if _, err := r.getOldReservationLocked(reservations); err != nil {
		return ErrInvalidReservation
	}
	if r.Size != 0 {
		return ErrInvalidSize
	}

	// Remove the reservation from the event, the client and the indexes, then
	// advance the queue into the freed slots.
	timeslot := r.getTimeslot()
	r.releaseSeatsLocked(r.Timeslot, &timeslot, reservations, clients)
	r.Confirmed = 0
	return reservations.UpdateLocked(*r, clients)
}

func (r *Reservation) checkBasicValidity() error {
	if r.Event == nil || r.Client == "" {
		return ErrInvalidReservation
	}
	return nil
}

func calculateNewReservation(timeslot Timeslot, r *Reservation) (int, int) {
	var freeSlots = timeslot.hasFree()
	var reserve = min(freeSlots, r.Size)
	var queue = r.Size - reserve
	return reserve, queue
}

func (r *Reservation) getOldReservationLocked(reservations *Reservations) (Reservation, error) {
	target, ok := reservations.ByID[r.Id]
	if !ok {
		return target, fmt.Errorf("invalid reservation id")
	}
	return target, nil
}

func (r *Reservation) getTimeslot() Timeslot {
	return r.Event.Timeslots[r.Timeslot]
}

func (r *Reservation) calculateAmendedReservationLocked(reservations *Reservations) (int, int) {
	var reserve	= 0
	var queue	= 0
	var size	= r.Size

	var oldReservation, _	= r.getOldReservationLocked(reservations)
	var timeslot 			= r.getTimeslot()
	var freeSlots			= timeslot.hasFree()
	var inQueue				= timeslot.countInQueue(r.Id)
	var additionalSlots 	= r.Size - oldReservation.Confirmed - inQueue

	if size == oldReservation.Size {
		return reserve, queue
	}
	if size > oldReservation.Size {
		reserve = min(freeSlots, additionalSlots)
		queue = additionalSlots - reserve
	} else if additionalSlots < 0 {
		if additionalSlots + inQueue >= 0 {
			queue = additionalSlots
		} else {
			queue = -inQueue
			reserve = additionalSlots + inQueue
		}
	}
	return reserve, queue
}

func (r *Reservation) updateTimeslotReservationsAndQueueLocked(
	reserve int,			queue int,
	timeslot *Timeslot,		reservations *Reservations,		clients *Clients,
) {
	if reserve < 0 {
		timeslot.purgeFromQueue(r.Id)
		timeslot.removeNfromReservations(r.Id, -reserve)
		promoteFromQueueLocked(timeslot, reservations, clients)
	} else if queue < 0 {
		timeslot.removeNfromQueue(r.Id, -queue)
	} else {
		timeslot.addToReservations(reserve, r.Id)
		timeslot.addToQueue(queue, r.Id)
	}
	// Counted, not added up: a reduction can promote queued seats.
	timeslot.Reserved = len(timeslot.Reservations)
	r.Event.Timeslots[r.Timeslot] = *timeslot
}

// releaseSeatsLocked removes every seat of the reservation from the timeslot
// at `at`, confirmed and queued, and advances that queue.
func (r *Reservation) releaseSeatsLocked(
	at utils.Epoch,		timeslot *Timeslot,		reservations *Reservations,		clients *Clients,
) {
	timeslot.purgeFromQueue(r.Id)
	timeslot.purgeFromReservations(r.Id)
	promoteFromQueueLocked(timeslot, reservations, clients)
	timeslot.Reserved = len(timeslot.Reservations)
	r.Event.Timeslots[at] = *timeslot
}

// promoteFromQueueLocked progresses the queue: top off reserve slots with
// reservations from the queue. The caller holds the locks; this method takes none.
func promoteFromQueueLocked(timeslot *Timeslot, reservations *Reservations, clients *Clients) int {
	var promote = 0
	freeSlots := timeslot.hasFree()
	if freeSlots > 0 {
		queueSize := timeslot.QueueSize()
		promote = min(freeSlots, queueSize)
	}
	if promote > 0 {
		var fromQueue, err = timeslot.popFromQueue(promote)
		updatePromotedReservationsLocked(fromQueue, reservations, clients)
		if err != nil {
			log.Println("error: over indexed request from queue")
		}
		timeslot.appendToReservationsFromList(fromQueue)
	}
	return promote
}

func updatePromotedReservationsLocked(promoted []crypt.ID, reservations *Reservations, clients *Clients) {
	for _, id := range promoted {
		reservation, found := reservations.ByID[id]
		if !found {
			continue
		}
		reservation.Confirmed++
		if err := reservations.UpdateLocked(reservation, clients); err != nil {
			log.Printf("error updating promoted reservation %v: %v", id, err)
		}
		// TODO: Notify
	}
}
