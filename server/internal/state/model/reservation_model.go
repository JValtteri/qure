package model

import (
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

// Register is the legacy locked entry point for direct model callers.
// Request handlers use state, which holds the locks itself and calls RegisterLocked.
func (r *Reservation) Register(reservations *Reservations, clients *Clients) error {
	Eventslock.Lock()
	defer Eventslock.Unlock()
	reservations.Lock()
	defer reservations.Unlock()
	clientsLock.Lock()
	defer clientsLock.Unlock()
	return r.RegisterLocked(reservations, clients)
}

// RegisterLocked propagates a reservation or returns an error for not enough
// room. It implements partial reservations. The caller must hold the event,
// reservation and client locks in that order; this method takes no locks.
func (r *Reservation) RegisterLocked(reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return fmt.Errorf("invalid reservation (event/client)")
	}

	timeslot := r.getTimeslot()
	reserve, queue := calculateNewReservation(timeslot, r)
	r.updateTimeslotReservationsAndQueueLocked(reserve, queue, &timeslot, reservations, clients)
	r.Confirmed = reserve
	return reservations.UpdateLocked(*r, clients)
}

// Amend is the legacy locked entry point for direct model callers.
func (r *Reservation) Amend(reservations *Reservations, clients *Clients) error {
	Eventslock.Lock()
	defer Eventslock.Unlock()
	reservations.Lock()
	defer reservations.Unlock()
	clientsLock.Lock()
	defer clientsLock.Unlock()
	return r.AmendLocked(reservations, clients)
}

// AmendLocked changes an existing reservation. It takes no locks; see RegisterLocked.
func (r *Reservation) AmendLocked(reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return fmt.Errorf("invalid reservation (event/client)")
	}
	oldReservation, err := r.getOldReservationLocked(reservations)
	if err != nil {
		return fmt.Errorf("invalid reservation (event/client)")
	}

	timeslot := oldReservation.getTimeslot()
	reserve, queue := r.calculateAmendedReservationLocked(reservations)
	if reserve == 0 && queue == 0 {
		return fmt.Errorf("No change")
	}
	r.updateTimeslotReservationsAndQueueLocked(reserve, queue, &timeslot, reservations, clients)
	r.Confirmed = oldReservation.Confirmed + reserve
	return reservations.UpdateLocked(*r, clients)
}

// Cancel is the legacy locked entry point for direct model callers.
func (r *Reservation) Cancel(reservations *Reservations, clients *Clients) error {
	Eventslock.Lock()
	defer Eventslock.Unlock()
	reservations.Lock()
	defer reservations.Unlock()
	clientsLock.Lock()
	defer clientsLock.Unlock()
	return r.CancelLocked(reservations, clients)
}

// CancelLocked removes a reservation and advances the queue. It takes no locks;
// see RegisterLocked.
func (r *Reservation) CancelLocked(reservations *Reservations, clients *Clients) error {
	if err := r.checkBasicValidity(); err != nil {
		return fmt.Errorf("invalid reservation (event/client)")
	}
	oldReservation, err := r.getOldReservationLocked(reservations)
	if err != nil {
		return fmt.Errorf("invalid reservation (event/client)")
	}
	if r.Size != 0 {
		return fmt.Errorf("Invalid size")
	}

	// Remove the reservation from the event, the client and the indexes, then
	// advance the queue into the freed slots.
	timeslot := oldReservation.getTimeslot()
	r.removeFromReservationsAndQueueLocked(&timeslot, reservations, clients)
	r.Confirmed = 0
	return reservations.UpdateLocked(*r, clients)
}

func (r *Reservation) checkBasicValidity() error {
	if r.Event == nil || r.Client == "" {
		return fmt.Errorf("invalid reservation (event/client)")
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
	var timeslot 			= oldReservation.getTimeslot()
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
	timeslot.Reserved += reserve
	r.Event.Timeslots[r.Timeslot] = *timeslot
}

func (r *Reservation) removeFromReservationsAndQueueLocked(
	timeslot *Timeslot,		reservations *Reservations,		clients *Clients,
) {
	timeslot.purgeFromQueue(r.Id)
	timeslot.purgeFromReservations(r.Id)
	promoteFromQueueLocked(timeslot, reservations, clients)
	timeslot.Reserved = len(timeslot.Reservations)
	r.Event.Timeslots[r.Timeslot] = *timeslot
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
