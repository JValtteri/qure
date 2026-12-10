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
	ResetReservations()
	t.Cleanup(func() {
		ResetEvents()
		ResetClients()
		ResetReservations()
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
	key, err := AddSession(client.Id, "guest", email, false, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	res := MakeReservation(key, email, "0.0.0.0", crypt.HashFingerprint("0.0.0.0"), 1, eventID, utils.Epoch(1100), "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %s", res.Error)
	}
	return eventID, res
}

// Reservation replies are small views; changing one cannot reach stored state.
func TestGetEventReservationsReturnsIndependentViews(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	listed, err := GetEventReservations(eventID)
	if err != nil {
		t.Fatalf("GetEventReservations: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected one reservation, got %d", len(listed))
	}
	listed[0].EventName = "changed"
	listed[0].EventID = "other"

	stored, err := GetEvent(eventID, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if slot := stored.Timeslots[1100]; slot.Size != 4 || len(slot.Reservations) != 1 {
		t.Fatalf("reply mutation changed stored timeslots: %+v", slot)
	}
	if stored.Name == "changed" || stored.ID == "other" {
		t.Fatalf("reply mutation changed stored event: %+v", stored)
	}
	if res.EventName == "" {
		t.Fatalf("reservation response event is missing")
	}
}

func TestGetEventReservationsReturnsViews(t *testing.T) {
	eventID, res := setupEventWithReservation(t)

	views, err := GetEventReservations(eventID)
	if err != nil {
		t.Fatalf("GetEventReservations: %v", err)
	}
	if len(views) != 1 {
		t.Fatalf("expected one reservation view, got %d", len(views))
	}
	if views[0].Id != res.Id || views[0].EventID != eventID || views[0].Confirmed != 1 {
		t.Fatalf("unexpected reservation view: %+v", views[0])
	}
}
