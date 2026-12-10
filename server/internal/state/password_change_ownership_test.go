package state

import (
	"errors"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
)

// A valid session for one account must not change another account's
// password, even when the caller knows that account's current password.
func TestPasswordChangeRejectsAnotherAccountsSession(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	fingerprint := crypt.HashFingerprint("0.0.0.0")
	victimID, victimKey, err := NewClientWithSession("guest", "victim@example.com", crypt.Key("victim-password"), fingerprint)
	if err != nil {
		t.Fatalf("NewClientWithSession victim: %v", err)
	}
	_, attackerKey, err := NewClientWithSession("guest", "attacker@example.com", crypt.Key("attacker-password"), fingerprint)
	if err != nil {
		t.Fatalf("NewClientWithSession attacker: %v", err)
	}

	key, err := ChangePasswordAndRotate("victim@example.com", attackerKey, "0.0.0.0",
		crypt.HashFingerprint("new-fingerprint"), crypt.Key("victim-password"), crypt.Key("taken-over"))

	if !errors.Is(err, ErrAuthentication) {
		t.Fatalf("expected ErrAuthentication, got key %q err %v", key, err)
	}
	if key != "" {
		t.Errorf("a rejected change issued a session: %q", key)
	}
	victim, found := GetClientByID(victimID)
	if !found {
		t.Fatal("victim disappeared")
	}
	if !passwordMatches(t, "victim-password", victim.Password) {
		t.Error("victim's password was changed")
	}
	if len(victim.Sessions) != 1 {
		t.Errorf("victim's sessions changed: %+v", victim.Sessions)
	}
	if _, err := ResumeSession(victimKey, "0.0.0.0"); err != nil {
		t.Errorf("victim's session was lost: %v", err)
	}
	if _, err := ResumeSession(attackerKey, "0.0.0.0"); err != nil {
		t.Errorf("attacker's own session was lost: %v", err)
	}
}

func TestPasswordChangeOfOwnAccountRotatesSessions(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)

	fingerprint := crypt.HashFingerprint("0.0.0.0")
	id, key, err := NewClientWithSession("guest", "owner@example.com", crypt.Key("old-password"), fingerprint)
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	otherKey, err := AddSession(id, "guest", "owner@example.com", false, fingerprint)
	if err != nil {
		t.Fatalf("AddSession: %v", err)
	}

	newKey, err := ChangePasswordAndRotate("owner@example.com", key, "0.0.0.0",
		crypt.HashFingerprint("0.0.0.0"), crypt.Key("old-password"), crypt.Key("new-password"))
	if err != nil {
		t.Fatalf("own password change: %v", err)
	}

	client, _ := GetClientByID(id)
	if !passwordMatches(t, "new-password", client.Password) {
		t.Error("new password not applied")
	}
	if _, err := ResumeSession(key, "0.0.0.0"); err == nil {
		t.Error("old session still valid")
	}
	if _, err := ResumeSession(otherKey, "0.0.0.0"); err == nil {
		t.Error("other old session still valid")
	}
	if _, err := ResumeSession(newKey, "0.0.0.0"); err != nil {
		t.Errorf("rotated session not valid: %v", err)
	}
}
