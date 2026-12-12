package state

import (
	"errors"
	"fmt"
	"log"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// getEventLocked requires eventsMu to be held by state.
func getEventLocked(id crypt.ID, isAdmin bool) (model.Event, bool) {
	event, ok := events[id]
	if !ok {
		return model.Event{}, false
	}
	if event.Draft && !isAdmin {
		return model.Event{}, false
	}
	return event, true
}

// getEventsLocked requires eventsMu to be held by state.
func getEventsLocked(isAdmin bool) []model.Event {
	var outEvents []model.Event
	for _, obj := range events {
		if !obj.Draft || isAdmin {
			outEvents = append(outEvents, obj)
		}
	}
	return outEvents
}

// ErrEventNotFound identifies an event ID with no stored event.
var ErrEventNotFound = errors.New("event doesn't exist")

func CreateEvent(eventObj model.Event) (crypt.ID, error) {
	eventsMu.Lock()
	defer eventsMu.Unlock()

	id := setId(&eventObj)
	// Staff sign-ups are made only through the staff endpoints.
	eventObj.StaffMembers = nil
	eventObj.Staff = 0
	if _, duplicate := events[id]; duplicate {
		return "0", fmt.Errorf("duplicate Event: %v", id)
	}
	events[id] = eventObj
	return id, nil
}

func EditEvent(updatedEvent model.Event) (crypt.ID, error) {
	eventsMu.Lock()
	defer eventsMu.Unlock()

	existing, ok := events[updatedEvent.ID]
	if !ok {
		return updatedEvent.ID, ErrEventNotFound
	}
	// Staff sign-ups are made only through the staff endpoints.
	updatedEvent.StaffMembers = existing.StaffMembers
	updatedEvent.Staff = existing.Staff
	updatedEvent.Timeslots = mergeSizesKeepBookings(updatedEvent.Timeslots, existing.Timeslots)
	events[updatedEvent.ID] = updatedEvent
	return updatedEvent.ID, nil
}

// mergeSizesKeepBookings merges the sizes from an edit into the stored
// timeslots and keeps their bookings. The reservations and queue of a
// timeslot are server-owned: a timeslot that already existed keeps them, even
// when its size is lowered (to 0 it is closed), and a new timeslot starts
// empty.
func mergeSizesKeepBookings(updated, existing map[utils.Epoch]model.Timeslot) map[utils.Epoch]model.Timeslot {
	kept := make(map[utils.Epoch]model.Timeslot, len(updated))
	for time, slot := range updated {
		stored := existing[time]
		kept[time] = model.Timeslot{
			Size:         slot.Size,
			Reserved:     stored.Reserved,
			Reservations: stored.Reservations,
			Queue:        stored.Queue,
		}
	}
	return kept
}

// GetEvent returns a deep copy of the event under the state-owned event lock.
func GetEvent(id crypt.ID, isAdmin bool) (model.Event, error) {
	eventsMu.RLock()
	defer eventsMu.RUnlock()

	event, ok := getEventLocked(id, isAdmin)
	if !ok {
		return model.Event{}, fmt.Errorf("event not found: %v", id)
	}
	cloned := event.Clone()
	if cloned == nil {
		return model.Event{}, fmt.Errorf("event not found: %v", id)
	}
	return *cloned, nil
}

// GetEvents returns deep copies of events under the state-owned event lock.
func GetEvents(isAdmin bool) []model.Event {
	eventsMu.RLock()
	defer eventsMu.RUnlock()

	out := getEventsLocked(isAdmin)
	copies := make([]model.Event, 0, len(out))
	for i := range out {
		cloned := out[i].Clone()
		if cloned != nil {
			copies = append(copies, *cloned)
		}
	}
	return copies
}

// getEventReservationIDsLocked requires eventsMu to be held.
func getEventReservationIDsLocked(id crypt.ID) ([]crypt.ID, error) {
	event, ok := getEventLocked(id, true)
	if !ok {
		return nil, fmt.Errorf("event not found: %v", id)
	}
	return event.GetReservations(), nil
}

// GetEventReservations is an ADMIN operation. Middleware must authenticate
// before calling it. Event and reservation reads share one lock snapshot, and
// callers receive small views rather than live reservations or events.
func GetEventReservations(id crypt.ID) ([]model.ReservationView, error) {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	reservationsMu.RLock()
	defer reservationsMu.RUnlock()

	reservationIDs, err := getEventReservationIDsLocked(id)
	if err != nil {
		return nil, err
	}
	views := make([]model.ReservationView, 0, len(reservationIDs))
	for _, reservationID := range reservationIDs {
		if res, found := getReservationByIDLocked(reservationID); found {
			views = append(views, newReservationView(res))
		}
	}
	return views, nil
}

func RemoveEvent(id crypt.ID) bool {
	unlock := lockReservationState()
	defer unlock()

	if _, ok := events[id]; !ok {
		return false
	}
	// Reservations are dropped with the event so none can point at a removed
	// event. The matching helper also clears client and email indexes.
	removeReservationsMatchingLocked(func(res model.Reservation) bool {
		return res.Event != nil && res.Event.ID == id
	})
	delete(events, id)
	return true
}

func ListEvents() {
	e := GetEvents(false)
	log.Println("Events: ", len(e))
	for _, obj := range e {
		log.Println("->   ", obj.Name, obj.ID)
	}
}

func setId(event *model.Event) crypt.ID {
	currentTime := utils.EpochNow()
	currentSeconds := currentTime % 60
	uID := event.DtStart + currentSeconds
	newID := crypt.ID(fmt.Sprintf("%v", uID))
	event.ID = newID
	return newID
}

// Only for testing low level functions
// handlers use middleware function
func EventFromJson(input []byte) model.Event {
	var event model.Event
	utils.LoadJSON(input, &event)
	return event
}
