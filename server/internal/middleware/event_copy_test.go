package middleware

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

// Event replies must own their timeslots: response encoding happens after the
// state call returns, while reservations may be changing the stored timeslots.
func TestGetEventsReturnsIndependentEventCopies(t *testing.T) {
	state.ResetEvents()
	event := state.EventFromJson(testjson.EventJson)
	event.LongDescription = "private long description"
	event.Append(model.Timeslot{
		Size:         2,
		Reserved:     1,
		Reservations: []crypt.ID{"reservation-1"},
		Queue:        []crypt.ID{"queued-1"},
	}, utils.Epoch(1100))
	id, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}

	events := GetEvents(EventRequest{})
	if len(events) != 1 {
		t.Fatalf("expected one event, got %d", len(events))
	}
	if events[0].LongDescription != "" {
		t.Fatalf("event list reply must redact the long description")
	}
	slot := events[0].Timeslots[1100]
	slot.Reservations[0] = "changed"
	slot.Queue = append(slot.Queue, "changed")
	events[0].Timeslots[1100] = slot
	delete(events[0].Timeslots, 1100)

	stored, err := state.GetEventCopy(id, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	if stored.LongDescription != "private long description" {
		t.Fatalf("reply mutation changed stored description: %q", stored.LongDescription)
	}
	storedSlot := stored.Timeslots[1100]
	if len(storedSlot.Reservations) != 1 || storedSlot.Reservations[0] != "reservation-1" {
		t.Fatalf("reply mutation changed stored reservations: %+v", storedSlot.Reservations)
	}
	if len(storedSlot.Queue) != 1 || storedSlot.Queue[0] != "queued-1" {
		t.Fatalf("reply mutation changed stored queue: %+v", storedSlot.Queue)
	}
}

func TestGetEventReturnsIndependentCopy(t *testing.T) {
	state.ResetEvents()
	event := state.EventFromJson(testjson.EventJson)
	event.Append(model.Timeslot{
		Size:         2,
		Reservations: []crypt.ID{"reservation-1"},
	}, utils.Epoch(1100))
	id, err := state.CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}

	reply := GetEvent(EventRequest{EventID: id})
	reply.Name = "changed"
	slot := reply.Timeslots[1100]
	slot.Reservations[0] = "changed"
	reply.Timeslots[1100] = slot

	stored, err := state.GetEventCopy(id, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	if stored.Name == "changed" {
		t.Fatalf("reply mutation changed stored name")
	}
	if stored.Timeslots[1100].Reservations[0] != "reservation-1" {
		t.Fatalf("reply mutation changed stored reservations: %+v", stored.Timeslots[1100].Reservations)
	}
}
