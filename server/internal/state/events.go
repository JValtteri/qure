package state

import (
	"log"
	"fmt"
	"github.com/JValtteri/qure/server/internal/utils"
	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)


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
	id := setId(&eventObj)
	model.Eventslock.Lock()
	defer model.Eventslock.Unlock()
    _, duplicate := events[id]
    if duplicate {
        return "0", fmt.Errorf("duplicate Event: %v", id)
    }
    events[eventObj.ID] = eventObj
    return id, nil
}

func EditEvent(updatedEvent model.Event) (crypt.ID, error) {
	model.Eventslock.Lock()
	defer model.Eventslock.Unlock()
	_, ok := events[updatedEvent.ID]
	if !ok {
		return updatedEvent.ID, fmt.Errorf("event doesn't exist")
	}
	events[updatedEvent.ID] = updatedEvent
	return updatedEvent.ID, nil
}

func GetEvent(id crypt.ID, isAdmin bool) (model.Event, error) {
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()
    event, ok := events[id]
    if !ok {
		return model.Event{}, fmt.Errorf("event not found: %v", id)
    }
    if event.Draft && !isAdmin {
		return model.Event{}, fmt.Errorf("event not found: %v", id)
	}
    return event, nil
}

func GetEvents(isAdmin bool) []model.Event {
	var outEvents []model.Event
	model.Eventslock.RLock()
	defer model.Eventslock.RUnlock()
    for _, obj := range events {
		if !obj.Draft || isAdmin {
            outEvents = append(outEvents, obj)
        }
    }
    return outEvents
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

// This is an ADMIN function. Middleware must implement authentication before calling this
func GetEventReservations(id crypt.ID) ([]model.Reservation, error) {
	var selectedReservations []model.Reservation

	event, err := GetEvent(id, true)
	if err != nil {
		return selectedReservations, fmt.Errorf("%v", err)
	}
	model.Eventslock.RLock()
	var reservationIDs []crypt.ID = event.GetReservations()
	model.Eventslock.RUnlock()

	reservations.RLock()
	defer reservations.RUnlock()

	for _, id := range reservationIDs {
		var reservation = reservations.ByID[id]
		selectedReservations = append(selectedReservations, reservation)
	}

	return selectedReservations, nil
}


func RemoveEvent(id crypt.ID) bool {
	model.Eventslock.Lock()
	defer model.Eventslock.Unlock()
    _, ok := events[id]
    if !ok {
        return false
    }
    // TODO: Notify people with reservations that the event is cancelled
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
