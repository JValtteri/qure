package state

import (
	"errors"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/testjson"
)

func newStaffTestEvent(t *testing.T, staffSlots int) crypt.ID {
	t.Helper()
	ResetEvents()
	event := EventFromJson(testjson.EventJson)
	event.StaffSlots = staffSlots
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	return id
}

func TestStaffSignupAndCancel(t *testing.T) {
	id := newStaffTestEvent(t, 2)

	staff, err := StaffSignup(id, "client-1", true)
	if err != nil || staff != 1 {
		t.Fatalf("sign up: staff=%v err=%v", staff, err)
	}
	// Signing up twice is a no-op.
	staff, err = StaffSignup(id, "client-1", true)
	if err != nil || staff != 1 {
		t.Fatalf("repeat sign up: staff=%v err=%v", staff, err)
	}
	event, _ := GetEvent(id, true)
	if !event.HasStaffMember("client-1") || event.Staff != 1 {
		t.Fatalf("stored event not updated: %+v", event)
	}

	staff, err = StaffSignup(id, "client-1", false)
	if err != nil || staff != 0 {
		t.Fatalf("cancel: staff=%v err=%v", staff, err)
	}
	// Cancelling when not signed up is a no-op.
	staff, err = StaffSignup(id, "client-1", false)
	if err != nil || staff != 0 {
		t.Fatalf("repeat cancel: staff=%v err=%v", staff, err)
	}
	event, _ = GetEvent(id, true)
	if event.HasStaffMember("client-1") || event.Staff != 0 {
		t.Fatalf("stored event not updated: %+v", event)
	}
}

func TestStaffSignupFull(t *testing.T) {
	id := newStaffTestEvent(t, 1)
	if _, err := StaffSignup(id, "client-1", true); err != nil {
		t.Fatalf("sign up: %v", err)
	}
	staff, err := StaffSignup(id, "client-2", true)
	if !errors.Is(err, ErrStaffFull) || staff != 1 {
		t.Fatalf("expected ErrStaffFull with staff=1, got staff=%v err=%v", staff, err)
	}
}

func TestStaffSignupUnknownEvent(t *testing.T) {
	ResetEvents()
	if _, err := StaffSignup("no-such-event", "client-1", true); !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("expected ErrEventNotFound, got %v", err)
	}
}

func TestCreateAndEditEventKeepStaffServerOwned(t *testing.T) {
	ResetEvents()
	event := EventFromJson(testjson.EventJson)
	event.StaffSlots = 3
	event.Staff = 2
	event.StaffMembers = []crypt.ID{"forged"}
	id, err := CreateEvent(event)
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	stored, _ := GetEvent(id, true)
	if stored.Staff != 0 || len(stored.StaffMembers) != 0 {
		t.Fatalf("create must not accept staff sign-ups: %+v", stored)
	}

	if _, err := StaffSignup(id, "client-1", true); err != nil {
		t.Fatalf("sign up: %v", err)
	}
	edit := stored
	edit.Name = "Edited"
	edit.Staff = 0
	edit.StaffMembers = nil
	if _, err := EditEvent(edit); err != nil {
		t.Fatalf("EditEvent: %v", err)
	}
	stored, _ = GetEvent(id, true)
	if stored.Name != "Edited" || stored.Staff != 1 || !stored.HasStaffMember("client-1") {
		t.Fatalf("edit must keep staff sign-ups: %+v", stored)
	}
}

func TestRemoveClientCancelsStaffSignups(t *testing.T) {
	ResetClients()
	id := newStaffTestEvent(t, 2)
	client, err := NewClient("staff", "staff@test", crypt.Key("password"), false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := StaffSignup(id, client.Id, true); err != nil {
		t.Fatalf("sign up: %v", err)
	}
	if err := RemoveClient(client.Id); err != nil {
		t.Fatalf("RemoveClient: %v", err)
	}
	stored, _ := GetEvent(id, true)
	if stored.Staff != 0 || stored.HasStaffMember(client.Id) {
		t.Fatalf("removed client still on staff: %+v", stored)
	}
}
