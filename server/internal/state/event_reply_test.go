package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
	"github.com/JValtteri/qure/server/internal/testjson"
	"github.com/JValtteri/qure/server/internal/utils"
)

func setupEventWithReservation(t *testing.T) (crypt.ID, model.ReservationView) {
	t.Helper()
	ResetEvents()
	ResetClients()
	reservations.ByID = make(map[crypt.ID]model.Reservation)
	reservations.ByEmail = make(map[string]*model.Reservation)
	t.Cleanup(func() {
		ResetEvents()
		ResetClients()
		reservations.ByID = make(map[crypt.ID]model.Reservation)
		reservations.ByEmail = make(map[string]*model.Reservation)
	})

	event := EventFromJson(testjson.EventJson)
	event.Timeslots[1100] = model.Timeslot{Size: 4}
	eventID, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	email := "event-reply@example.com"
	client, err := NewClient("guest", email, crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	key, err := AddSession(client.Id, "guest", email, false, crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	res := MakeReservation(key, email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, utils.Epoch(1100), "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %s", res.Error)
	}
	return eventID, res
}

// Event reservation replies must not carry the stored event's timeslot map.
func TestGetEventReservationsReturnsIndependentEvents(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	listed, err := GetEventReservations(eventID)
	if err != nil {
		t.Fatalf("GetEventReservations: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected one reservation, got %d", len(listed))
	}
	if listed[0].Event == nil {
		t.Fatalf("reservation reply has no event")
	}
	listed[0].Event.Timeslots[1100] = model.Timeslot{Size: 99}
	listed[0].Event.Name = "changed"

	stored, err := GetEventCopy(eventID, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	if slot := stored.Timeslots[1100]; slot.Size != 4 || len(slot.Reservations) != 1 {
		t.Fatalf("reply mutation changed stored timeslots: %+v", slot)
	}
	if stored.Name == "changed" {
		t.Fatalf("reply mutation changed stored event name")
	}
	if res.EventName == "" {
		t.Fatalf("reservation response event is missing")
	}
}

func TestGetEventReservationsCopyReturnsViews(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	views, err := GetEventReservationsCopy(eventID)
	if err != nil {
		t.Fatalf("GetEventReservationsCopy: %v", err)
	}
	if len(views) != 1 {
		t.Fatalf("expected one reservation view, got %d", len(views))
	}
	if views[0].Id != res.Id || views[0].EventID != eventID || views[0].Confirmed != 1 {
		t.Fatalf("unexpected reservation view: %+v", views[0])
	}
}
