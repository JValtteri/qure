package state

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
)

// A reservation that fails must not leave behind the temporary client (or its
// session) created for it; otherwise the email can't be used again without
// logging in.
func TestFailedReservationLeavesNoTemporaryClient(t *testing.T) {
	eventID := newCodeTestEvent(t)
	email := "temp@example"
	hash := crypt.HashFingerprint(codeFingerprint)
	sessionsBefore := len(clients.BySession)

	failed := MakeReservation("0", email, codeFingerprint, hash, 1, "no-such-event", 1100, "")
	if failed.ErrorCode != errcode.EventNotFound {
		t.Fatalf("expected %q, got %q (%q)", errcode.EventNotFound, failed.ErrorCode, failed.Error)
	}
	if ClientEmailExists(email) {
		t.Errorf("failed reservation left a temporary client for %q", email)
	}
	if len(clients.BySession) != sessionsBefore {
		t.Errorf("failed reservation left a session: %d sessions, expected %d", len(clients.BySession), sessionsBefore)
	}
	if failed.Session != "" {
		t.Errorf("failed reservation returned session key %q for a removed client", failed.Session)
	}

	retry := MakeReservation("0", email, codeFingerprint, hash, 1, eventID, 1100, "")
	if retry.Error != "" {
		t.Fatalf("retry with the same email failed: %q (%q)", retry.Error, retry.ErrorCode)
	}
	if !ClientEmailExists(email) {
		t.Errorf("successful reservation should keep its temporary client")
	}
}

// A failure for a logged-in client must not remove that client.
func TestFailedReservationKeepsExistingClient(t *testing.T) {
	newCodeTestEvent(t)
	email := "member@example"
	if _, err := NewClient("guest", email, crypt.Key("password"), false); err != nil {
		t.Fatalf("creating client: %v", err)
	}
	client, _ := GetClientByEmail(email)
	sessionKey, err := AddSession(client.Id, "guest", email, false, crypt.HashFingerprint(codeFingerprint))
	if err != nil {
		t.Fatalf("adding session: %v", err)
	}

	failed := MakeReservation(sessionKey, email, codeFingerprint, crypt.HashFingerprint(codeFingerprint), 1, "no-such-event", 1100, "")
	if failed.ErrorCode != errcode.EventNotFound {
		t.Fatalf("expected %q, got %q", errcode.EventNotFound, failed.ErrorCode)
	}
	if !ClientEmailExists(email) {
		t.Errorf("a failed reservation removed the logged-in client")
	}
}
