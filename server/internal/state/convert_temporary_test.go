package state

import (
	"errors"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/utils"
)

const convertFingerprint = "0.0.0.0"

// newBookedTempClient books anonymously, which creates a temporary client
// whose password is the reservation ID. It returns the session and that ID.
func newBookedTempClient(t *testing.T, email string) (crypt.Key, crypt.ID) {
	t.Helper()
	eventID := newCodeTestEvent(t)
	t.Cleanup(ResetClients)
	res := MakeReservation("", email, convertFingerprint, crypt.HashFingerprint(convertFingerprint), 1, eventID, 1100, "")
	if res.Error != "" {
		t.Fatalf("anonymous booking failed: %q (%q)", res.Error, res.ErrorCode)
	}
	return res.Session, res.Id
}

func convert(email string, key crypt.Key, newPassword crypt.Key) (crypt.Key, error) {
	return ConvertTemporaryClient(email, key, convertFingerprint,
		crypt.HashFingerprint(convertFingerprint), newPassword)
}

func expectNormalAccount(t *testing.T, email string) {
	t.Helper()
	client, _ := GetClientByEmail(email)
	if client.IsTemporary {
		t.Error("account is still temporary")
	}
	if client.ExpiresDt != calculateExpiration(false) {
		t.Errorf("account expires at %v, expected never (%v)", client.ExpiresDt, calculateExpiration(false))
	}
}

func TestTemporaryClientStartsWithGeneratedPassword(t *testing.T) {
	newBookedTempClient(t, "guest@example.com")
	client, _ := GetClientByEmail("guest@example.com")
	if !client.IsTemporary || client.PasswordChosen {
		t.Errorf("expected a temporary account with a generated password, got temporary=%v chosen=%v",
			client.IsTemporary, client.PasswordChosen)
	}
	if client.ExpiresDt <= utils.EpochNow() || client.ExpiresDt == calculateExpiration(false) {
		t.Errorf("temporary account has no temporary expiry: %v", client.ExpiresDt)
	}
}

func TestConvertWithGeneratedPasswordRequiresNewPassword(t *testing.T) {
	key, reservationID := newBookedTempClient(t, "guest@example.com")

	_, err := convert("guest@example.com", key, "")

	if !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("expected ErrPasswordRequired, got %v", err)
	}
	client, _ := GetClientByEmail("guest@example.com")
	if !client.IsTemporary {
		t.Error("account was converted without the required password")
	}
	if !passwordMatches(t, crypt.Key(reservationID), client.Password) {
		t.Error("password changed")
	}
}

func TestConvertWithGeneratedPasswordChangesPasswordAndRotatesSession(t *testing.T) {
	key, reservationID := newBookedTempClient(t, "guest@example.com")

	newKey, err := convert("guest@example.com", key, "my-own-password")
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}

	expectNormalAccount(t, "guest@example.com")
	client, _ := GetClientByEmail("guest@example.com")
	if !passwordMatches(t, "my-own-password", client.Password) {
		t.Error("new password not applied")
	}
	if passwordMatches(t, crypt.Key(reservationID), client.Password) {
		t.Error("reservation ID still works as the password")
	}
	if !client.PasswordChosen {
		t.Error("password still marked as generated")
	}
	if _, err := ResumeSession(key, convertFingerprint); err == nil {
		t.Error("old session still valid after the password change")
	}
	if _, err := ResumeSession(newKey, convertFingerprint); err != nil {
		t.Errorf("rotated session not valid: %v", err)
	}
}

func TestConvertWithChosenPasswordNeedsOnlyConfirmation(t *testing.T) {
	key, reservationID := newBookedTempClient(t, "guest@example.com")
	key, err := ChangePasswordAndRotate("guest@example.com", key, convertFingerprint,
		crypt.HashFingerprint(convertFingerprint), crypt.Key(reservationID), "chosen-password")
	if err != nil {
		t.Fatalf("password change: %v", err)
	}

	sameKey, err := convert("guest@example.com", key, "")
	if err != nil {
		t.Fatalf("conversion failed: %v", err)
	}

	expectNormalAccount(t, "guest@example.com")
	client, _ := GetClientByEmail("guest@example.com")
	if !passwordMatches(t, "chosen-password", client.Password) {
		t.Error("password changed")
	}
	if sameKey != key {
		t.Error("session was rotated although the password did not change")
	}
	if _, err := ResumeSession(key, convertFingerprint); err != nil {
		t.Errorf("session lost: %v", err)
	}
}

func TestConvertRefusesNormalAccount(t *testing.T) {
	ResetClients()
	t.Cleanup(ResetClients)
	_, key, err := NewClientWithSession("guest", "member@example.com", "member-password",
		crypt.HashFingerprint(convertFingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	_, err = convert("member@example.com", key, "another-password")

	if !errors.Is(err, ErrNotTemporary) {
		t.Fatalf("expected ErrNotTemporary, got %v", err)
	}
	client, _ := GetClientByEmail("member@example.com")
	if !passwordMatches(t, "member-password", client.Password) {
		t.Error("password changed")
	}
}

// A valid session for one account must not convert another account, even
// a temporary one whose email the caller knows.
func TestConvertRejectsAnotherAccountsSession(t *testing.T) {
	victimKey, reservationID := newBookedTempClient(t, "victim@example.com")
	_, attackerKey, err := NewClientWithSession("guest", "attacker@example.com", "attacker-password",
		crypt.HashFingerprint(convertFingerprint))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}

	key, err := convert("victim@example.com", attackerKey, "taken-over")

	if !errors.Is(err, ErrAuthentication) {
		t.Fatalf("expected ErrAuthentication, got key %q err %v", key, err)
	}
	victim, _ := GetClientByEmail("victim@example.com")
	if !victim.IsTemporary {
		t.Error("victim's account was converted")
	}
	if !passwordMatches(t, crypt.Key(reservationID), victim.Password) {
		t.Error("victim's password was changed")
	}
	if _, err := ResumeSession(victimKey, convertFingerprint); err != nil {
		t.Errorf("victim's session was lost: %v", err)
	}
}

func TestConvertRejectsStaleSession(t *testing.T) {
	key, _ := newBookedTempClient(t, "guest@example.com")
	if err := RemoveSession(key); err != nil {
		t.Fatalf("RemoveSession: %v", err)
	}

	_, err := convert("guest@example.com", key, "my-own-password")

	if !errors.Is(err, ErrAuthentication) {
		t.Fatalf("expected ErrAuthentication, got %v", err)
	}
	client, _ := GetClientByEmail("guest@example.com")
	if !client.IsTemporary {
		t.Error("account was converted through a stale session")
	}
}

func TestPasswordChangesMarkPasswordChosen(t *testing.T) {
	_, _ = newBookedTempClient(t, "reset@example.com")
	client, _ := GetClientByEmail("reset@example.com")
	if err := ResetClientPassword(client.Id, "admin-set-password"); err != nil {
		t.Fatalf("ResetClientPassword: %v", err)
	}
	client, _ = GetClientByEmail("reset@example.com")
	if !client.PasswordChosen {
		t.Error("admin reset left the password marked as generated")
	}
}
