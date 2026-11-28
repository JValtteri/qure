package state

import (
	"fmt"
	"log"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/utils"
)

// getEventLocked requires eventsMu and model.Eventslock to be held by state.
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

// getEventsLocked requires eventsMu and model.Eventslock to be held by state.
func getEventsLocked(isAdmin bool) []model.Event {
	var outEvents []model.Event
	for _, obj := range events {
		if !obj.Draft || isAdmin {
			outEvents = append(outEvents, obj)
		}
	}
	return outEvents
}

func CreateEvent(eventObj model.Event) (crypt.ID, error) {
	eventsMu.Lock()
	defer eventsMu.Unlock()
	model.Eventslock.Lock()
	defer model.Eventslock.Unlock()

	id := setId(&eventObj)
	if _, duplicate := events[id]; duplicate {
		return "0", fmt.Errorf("duplicate Event: %v", id)
	}
	events[id] = eventObj
	return id, nil
}

func EditEvent(updatedEvent model.Event) (crypt.ID, error) {
	eventsMu.Lock()
	defer eventsMu.Unlock()
	model.Eventslock.Lock()
	defer model.Eventslock.Unlock()

	if _, ok := events[updatedEvent.ID]; !ok {
		return updatedEvent.ID, fmt.Errorf("event doesn't exist")
	}
	events[updatedEvent.ID] = updatedEvent
	return updatedEvent.ID, nil
}

func GetEvent(id crypt.ID, isAdmin bool) (model.Event, error) {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()

	event, ok := getEventLocked(id, isAdmin)
	if !ok {
		return model.Event{}, fmt.Errorf("event not found: %v", id)
	}
	return event, nil
}

func GetEvents(isAdmin bool) []model.Event {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()
	return getEventsLocked(isAdmin)
}

// GetEventCopy returns a deep copy of the event under the state-owned event lock.
func GetEventCopy(id crypt.ID, isAdmin bool) (model.Event, error) {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()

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

// GetEventsCopy returns deep copies of events under the state-owned event lock.
func GetEventsCopy(isAdmin bool) []model.Event {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()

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

// getEventReservationIDsLocked requires eventsMu and model.Eventslock to be held.
func getEventReservationIDsLocked(id crypt.ID) ([]crypt.ID, error) {
	event, ok := getEventLocked(id, true)
	if !ok {
		return nil, fmt.Errorf("event not found: %v", id)
	}
	return event.GetReservations(), nil
}

// This is an ADMIN function. Middleware must implement authentication before calling this.
// Both locks are held for the whole read so the event and its reservations are one snapshot.
func GetEventReservations(id crypt.ID) ([]model.Reservation, error) {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()
	reservationsMu.RLock()
	defer reservationsMu.RUnlock()
	reservations.RLock()
	defer reservations.RUnlock()

	reservationIDs, err := getEventReservationIDsLocked(id)
	if err != nil {
		return nil, err
	}
	var selectedReservations []model.Reservation
	for _, reservationID := range reservationIDs {
		res, found := getReservationByIDLocked(reservationID)
		if !found {
			continue
		}
		reply := res
		if res.Event != nil {
			reply.Event = res.Event.Clone()
		}
		selectedReservations = append(selectedReservations, reply)
	}
	return selectedReservations, nil
}

// GetEventReservationsCopy returns small reservation views from one locked
// event/reservation snapshot. Timeslot maps are not copied for these replies.
func GetEventReservationsCopy(id crypt.ID) ([]model.ReservationView, error) {
	eventsMu.RLock()
	defer eventsMu.RUnlock()
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()
	reservationsMu.RLock()
	defer reservationsMu.RUnlock()
	reservations.RLock()
	defer reservations.RUnlock()

	reservationIDs, err := getEventReservationIDsLocked(id)
	if err != nil {
		return nil, err
	}
	views := make([]model.ReservationView, 0, len(reservationIDs))
	for _, reservationID := range reservationIDs {
		if res, found := getReservationByIDLocked(reservationID); found {
			views = append(views, model.NewReservationView(res))
		}
	}
	return views, nil
}

func RemoveEvent(id crypt.ID) bool {
	eventsMu.Lock()
	defer eventsMu.Unlock()
	model.Eventslock.Lock()
	defer model.Eventslock.Unlock()

	if _, ok := events[id]; !ok {
		return false
	}
	// TODO: Notify people with reservations that the event is cancelled
	delete(events, id)
	return true
}

func ListEvents() {
	e := GetEventsCopy(false)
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
