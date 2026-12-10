package middleware

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/testjson"
)

func loginAs(t *testing.T, role string, name string, fingerprint string) crypt.Key {
	t.Helper()
	password := crypt.Key("password123")
	if _, err := state.NewClient(role, name, password, false); err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	auth := Login(LoginRequest{User: name, Password: password, HashPrint: crypt.GenerateHash(fingerprint)})
	return auth.SessionKey
}

func TestStaffSignupToggle(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	id, err := state.CreateEvent(state.EventFromJson(testjson.EventJson))
	if err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	staffKey := loginAs(t, "staff", "staff@test", "staffprint")
	adminKey := loginAs(t, "admin", "admin@test", "adminprint")

	resp := StaffSignup(EventRequest{EventID: id, SessionKey: staffKey, Fingerprint: "staffprint"})
	if !resp.Success || resp.Staff != 1 || !resp.StaffSignedUp {
		t.Fatalf("staff sign up: %+v", resp)
	}
	resp = StaffSignup(EventRequest{EventID: id, SessionKey: adminKey, Fingerprint: "adminprint"})
	if !resp.Success || resp.Staff != 2 {
		t.Fatalf("admin sign up: %+v", resp)
	}

	detail := GetEvent(EventRequest{EventID: id, SessionKey: staffKey, Fingerprint: "staffprint"})
	if !detail.StaffSignedUp || detail.Staff != 2 {
		t.Fatalf("event detail for signed-up staff: %+v", detail)
	}
	anonymous := GetEvent(EventRequest{EventID: id})
	if anonymous.StaffSignedUp {
		t.Fatalf("anonymous caller must not be reported as signed up")
	}

	resp = StaffCancel(EventRequest{EventID: id, SessionKey: staffKey, Fingerprint: "staffprint"})
	if !resp.Success || resp.Staff != 1 || resp.StaffSignedUp {
		t.Fatalf("staff cancel: %+v", resp)
	}
	detail = GetEvent(EventRequest{EventID: id, SessionKey: staffKey, Fingerprint: "staffprint"})
	if detail.StaffSignedUp {
		t.Fatalf("cancelled staff still reported as signed up")
	}
}

func TestStaffSignupRejectsGuests(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	id, _ := state.CreateEvent(state.EventFromJson(testjson.EventJson))
	guestKey := loginAs(t, "guest", "guest@test", "guestprint")

	resp := StaffSignup(EventRequest{EventID: id, SessionKey: guestKey, Fingerprint: "guestprint"})
	if resp.Success || resp.ErrorCode != errcode.AuthFailed {
		t.Fatalf("guest sign up must fail: %+v", resp)
	}
	resp = StaffSignup(EventRequest{EventID: id})
	if resp.Success || resp.ErrorCode != errcode.AuthFailed {
		t.Fatalf("anonymous sign up must fail: %+v", resp)
	}
}

func TestStaffSignupErrorCodes(t *testing.T) {
	state.ResetEvents()
	state.ResetClients()
	event := state.EventFromJson(testjson.EventJson)
	event.StaffSlots = 1
	id, _ := state.CreateEvent(event)
	firstKey := loginAs(t, "staff", "first@test", "firstprint")
	secondKey := loginAs(t, "staff", "second@test", "secondprint")

	StaffSignup(EventRequest{EventID: id, SessionKey: firstKey, Fingerprint: "firstprint"})
	resp := StaffSignup(EventRequest{EventID: id, SessionKey: secondKey, Fingerprint: "secondprint"})
	if resp.Success || resp.ErrorCode != errcode.StaffFull || resp.StaffSignedUp {
		t.Fatalf("expected staff_full: %+v", resp)
	}
	resp = StaffSignup(EventRequest{EventID: "missing", SessionKey: secondKey, Fingerprint: "secondprint"})
	if resp.Success || resp.ErrorCode != errcode.EventNotFound {
		t.Fatalf("expected event_not_found: %+v", resp)
	}
}
