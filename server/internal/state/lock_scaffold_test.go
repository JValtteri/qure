package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/state/model"
)

func TestStateOwnedLocksExist(t *testing.T) {
	// compile-time/use checks in same package; locks must be private to state package.
	clientsMu.Lock()
	clientsMu.Unlock()
	eventsMu.RLock()
	eventsMu.RUnlock()
	reservationsMu.Lock()
	reservationsMu.Unlock()
}

func TestGetClientByIDCopyReturnsClone(t *testing.T) {
	ResetClients()
	email := "copy@example.com"
	client, err := NewClient("test", email, crypt.Key("pw"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, ok := GetClientByIDCopy(client.Id)
	if !ok {
		t.Fatalf("expected found")
	}
	got.Email = "mutated"
	orig, ok2 := GetClientByID(client.Id)
	if !ok2 || orig == nil {
		t.Fatalf("original not found")
	}
	if orig.Email == "mutated" {
		t.Fatalf("GetClientByIDCopy returned live client")
	}
	_ = model.Client{}
}

func TestGetClientByEmailCopyReturnsClone(t *testing.T) {
	ResetClients()
	email := "copy2@example.com"
	_, err := NewClient("test", email, crypt.Key("pw"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, ok := GetClientByEmailCopy(email)
	if !ok {
		t.Fatalf("expected found")
	}
	got.Email = "mutated"
	orig, ok2 := GetClientByEmail(email)
	if !ok2 || orig.Email == "mutated" {
		t.Fatalf("original mutated")
	}
}

func TestGetClientBySessionCopyReturnsClone(t *testing.T) {
	ResetClients()
	email := "copy3@example.com"
	client, err := NewClient("test", email, crypt.Key("pw"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	key, err := AddSession(client.Id, "test", email, false, "fp")
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}
	got, ok := GetClientBySessionCopy(key)
	if !ok {
		t.Fatalf("expected found")
	}
	got.Email = "mutated"
	orig, ok2 := GetClientBySession(key)
	if !ok2 || orig.Email == "mutated" {
		t.Fatalf("original mutated")
	}
}

func TestGetEventCopyReturnsDeepCopy(t *testing.T) {
	ResetEvents()
	event := EventFromJson([]byte(`{"Name":"E","ShortDescription":"","LongDescription":"","Draft":false,"DtStart":1000,"DtEnd":2000,"StaffSlots":0,"Staff":0,"Timeslots":{"1000":{"Size":2,"Reserved":0,"Reservations":[],"Queue":[]}}}`))
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	got, err := GetEventCopy(id, true)
	if err != nil {
		t.Fatalf("GetEventCopy: %v", err)
	}
	ts := got.Timeslots[1000]
	ts.Reservations = append(ts.Reservations, "r1")
	got.Timeslots[1000] = ts

	orig, err := GetEvent(id, true)
	if err != nil {
		t.Fatalf("GetEvent: %v", err)
	}
	if len(orig.Timeslots[1000].Reservations) != 0 {
		t.Fatalf("original event mutated")
	}
}

func TestGetEventsCopyReturnsDeepCopies(t *testing.T) {
	ResetEvents()
	event := EventFromJson([]byte(`{"Name":"E","ShortDescription":"","LongDescription":"","Draft":false,"DtStart":1000,"DtEnd":2000,"StaffSlots":0,"Staff":0,"Timeslots":{"1000":{"Size":2,"Reserved":0,"Reservations":[],"Queue":[]}}}`))
	_, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	copies := GetEventsCopy(true)
	if len(copies) != 1 {
		t.Fatalf("expected 1 event")
	}
	ts := copies[0].Timeslots[1000]
	ts.Reservations = append(ts.Reservations, "r1")
	copies[0].Timeslots[1000] = ts
	orig := GetEvents(true)
	if len(orig[0].Timeslots[1000].Reservations) != 0 {
		t.Fatalf("original mutated")
	}
}

func TestGetReservationViewCopy(t *testing.T) {
	ResetEvents()
	ResetClients()
	reservations.ByID = make(map[crypt.ID]model.Reservation)
	reservations.ByEmail = make(map[string]*model.Reservation)
	event := EventFromJson([]byte(`{"Name":"E","ShortDescription":"","LongDescription":"","Draft":false,"DtStart":1000,"DtEnd":2000,"StaffSlots":0,"Staff":0,"Timeslots":{"1000":{"Size":2,"Reserved":0,"Reservations":[],"Queue":[]}}}`))
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	_, _ = NewClient("test", "rv@example.com", crypt.Key("pw"), false)
	client, _ := GetClientByEmail("rv@example.com")
	key, _ := AddSession(client.Id, "test", "rv@example.com", false, "fp")
	res := MakeReservation(key, "rv@example.com", "fp", crypt.GenerateHash("fp"), 1, id, 1000, "")
	if res.Error != "" {
		t.Fatalf("MakeReservation: %s", res.Error)
	}
	view, ok := GetReservationViewCopy(res.Id)
	if !ok {
		t.Fatalf("expected reservation view")
	}
	if view.Id != res.Id || view.Client == "" || view.EventID != id {
		t.Fatalf("unexpected view: %+v", view)
	}
}
