package state

import (
	"errors"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

// failSessionKeys replaces the session-key generator for one test. The
// generator is only called while state locks are held by a state operation.
func failSessionKeys(t *testing.T) func() {
	t.Helper()
	original := createSessionKey
	createSessionKey = func() (crypt.Key, error) {
		return "", errors.New("injected session key failure")
	}
	restore := func() { createSessionKey = original }
	t.Cleanup(restore)
	return restore
}

func TestNewClientWithSessionFailureLeavesNoClient(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "atomic-register@example.com"
	fingerprint := crypt.GenerateHash("0.0.0.0")
	restore := failSessionKeys(t)

	id, key, err := NewClientWithSession("guest", email, crypt.Key("password"), fingerprint)
	if err == nil {
		t.Fatal("expected session creation to fail")
	}
	if id != "" || key != "" {
		t.Fatalf("failed registration returned an ID or session: %q, %q", id, key)
	}
	if _, found := GetClientByEmail(email); found {
		t.Fatal("client was registered despite the session failure")
	}
	if len(clients.ByID) != 0 || len(clients.BySession) != 0 {
		t.Fatalf("partial client state after failed registration: %d clients, %d sessions", len(clients.ByID), len(clients.BySession))
	}

	restore()
	if _, _, err := NewClientWithSession("guest", email, crypt.Key("password"), fingerprint); err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
	if _, found := GetClientByEmail(email); !found {
		t.Fatal("registration did not recover after the injected failure")
	}
}

func TestChangePasswordAndRotateFailureKeepsPasswordAndSessions(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	email := "atomic-password@example.com"
	id, key, err := NewClientWithSession("guest", email, crypt.Key("old-password"), crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	otherKey, err := AddSession(id, "guest", email, false, crypt.GenerateHash("0.0.0.0"))
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	restore := failSessionKeys(t)
	_, err = ChangePasswordAndRotate(email, key, "0.0.0.0", crypt.GenerateHash("new-fingerprint"),
		crypt.Key("old-password"), crypt.Key("new-password"))
	if err == nil {
		t.Fatal("expected session rotation to fail")
	}

	client, found := GetClientByID(id)
	if !found {
		t.Fatal("client disappeared after failed rotation")
	}
	if !crypt.CompareToHash("old-password", client.Password) {
		t.Fatal("password changed despite the session failure")
	}
	if crypt.CompareToHash("new-password", client.Password) {
		t.Fatal("new password was applied despite the session failure")
	}
	if len(client.Sessions) != 2 {
		t.Fatalf("sessions were cleared despite the failure: %+v", client.Sessions)
	}
	if _, err := ResumeSession(key, "0.0.0.0"); err != nil {
		t.Fatalf("old session was lost after failed rotation: %v", err)
	}
	if _, err := ResumeSession(otherKey, "0.0.0.0"); err != nil {
		t.Fatalf("second session was lost after failed rotation: %v", err)
	}

	restore()
	newKey, err := ChangePasswordAndRotate(email, key, "0.0.0.0", crypt.GenerateHash("new-fingerprint"),
		crypt.Key("old-password"), crypt.Key("new-password"))
	if err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
	if _, err := ResumeSession(key, "0.0.0.0"); err == nil {
		t.Fatal("old session still valid after successful rotation")
	}
	if _, err := ResumeSession(newKey, "0.0.0.0"); err != nil {
		t.Fatalf("new session not valid after rotation: %v", err)
	}
}

func TestReservationTemporaryClientFailureLeavesNoClient(t *testing.T) {
	resetReservationState(t)
	const slot utils.Epoch = 1100
	eventID := setupReservationEvent(t, 2, slot)
	email := "atomic-guest@example.com"

	restore := failSessionKeys(t)
	res := MakeReservation("0", email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, slot, "")
	if res.Error == "" {
		t.Fatal("expected temporary client creation to fail")
	}
	if _, found := GetClientByEmail(email); found {
		t.Fatal("temporary client was registered despite the session failure")
	}
	if len(clients.ByID) != 0 || len(clients.BySession) != 0 {
		t.Fatalf("partial temporary client state: %d clients, %d sessions", len(clients.ByID), len(clients.BySession))
	}
	if len(reservations.ByID) != 0 {
		t.Fatalf("reservation was stored despite the failed temporary client: %+v", reservations.ByID)
	}

	restore()
	res = MakeReservation("0", email, "0.0.0.0", crypt.GenerateHash("0.0.0.0"), 1, eventID, slot, "")
	if res.Error != "" {
		t.Fatalf("retry after failure: %s", res.Error)
	}
	if _, found := GetClientByEmail(email); !found {
		t.Fatal("temporary client was not created after the injected failure cleared")
	}
}
