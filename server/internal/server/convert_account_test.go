package server

import (
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	"github.com/JValtteri/qure/server/internal/errcode"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

func postConvert(t *testing.T, user string, key crypt.Key, newPassword crypt.Key) (ware.PasswordChangeResponse, crypt.Key) {
	t.Helper()
	return postAPISession[ware.PasswordChangeResponse](t, convertAccount, utils.UnloadJSON(ware.ConvertAccountRequest{
		User:        user,
		SessionKey:  key,
		Fingerprint: "0.0.0.0",
		NewPassword: newPassword,
	}))
}

func sessionAuth(t *testing.T, key crypt.Key) ware.Authentication {
	t.Helper()
	return postAPI[ware.Authentication](t, authenticateSession,
		utils.UnloadJSON(ware.AuthenticateRequest{SessionKey: key, Fingerprint: "0.0.0.0"}))
}

func TestSessionReplyDescribesTemporaryAccount(t *testing.T) {
	booking := bookAnonymously(t)
	client, _ := state.GetClientByEmail(anonymousEmail)

	auth := sessionAuth(t, booking.key)

	if !auth.IsTemporary || !auth.GeneratedPassword {
		t.Errorf("expected a temporary account with a generated password, got %+v", auth)
	}
	if auth.ExpiresDt != client.ExpiresDt || auth.ExpiresDt == 0 {
		t.Errorf("expected expiry %v, got %v", client.ExpiresDt, auth.ExpiresDt)
	}
}

func TestLoginReplyDescribesTemporaryAccount(t *testing.T) {
	booking := bookAnonymously(t)

	auth := postAPI[ware.Authentication](t, loginUser, loginBody(anonymousEmail, crypt.Key(booking.id)))

	if !auth.Authenticated || !auth.IsTemporary || !auth.GeneratedPassword || auth.ExpiresDt == 0 {
		t.Errorf("expected a temporary account with a generated password, got %+v", auth)
	}
}

func TestSessionReplyOfNormalAccountIsNotTemporary(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "member@example.com")

	auth := sessionAuth(t, key)

	if !auth.Authenticated || auth.IsTemporary || auth.GeneratedPassword {
		t.Errorf("expected a normal account, got %+v", auth)
	}
}

func TestChosenPasswordIsNoLongerGenerated(t *testing.T) {
	booking := bookAnonymously(t)
	_, key := setPassword(t, booking.key, crypt.Key(booking.id), chosenPassword)

	auth := sessionAuth(t, key)

	if !auth.IsTemporary || auth.GeneratedPassword {
		t.Errorf("expected a temporary account with a chosen password, got %+v", auth)
	}
}

func TestConvertWithGeneratedPasswordSetsNewPassword(t *testing.T) {
	booking := bookAnonymously(t)

	converted, newKey := postConvert(t, anonymousEmail, booking.key, chosenPassword)

	if !converted.Success {
		t.Fatalf("conversion failed: %q (%q)", converted.Error, converted.ErrorCode)
	}
	if newKey == "" || newKey == booking.key {
		t.Errorf("conversion with a password change did not rotate the session: %q", newKey)
	}
	auth := sessionAuth(t, newKey)
	if auth.IsTemporary || auth.GeneratedPassword {
		t.Errorf("account still temporary after conversion: %+v", auth)
	}
	if !canLogIn(t, chosenPassword) {
		t.Error("cannot log in with the new password")
	}
	if canLogIn(t, crypt.Key(booking.id)) {
		t.Error("the reservation ID still works as the password")
	}
}

func TestConvertWithGeneratedPasswordRejectsShortPassword(t *testing.T) {
	booking := bookAnonymously(t)

	for _, password := range []crypt.Key{"", "x"} {
		converted, _ := postConvert(t, anonymousEmail, booking.key, password)
		if converted.Success || converted.ErrorCode != errcode.PasswordTooShort {
			t.Errorf("password %q: expected %q, got %+v", password, errcode.PasswordTooShort, converted)
		}
		if converted.ErrorParams["min"] == "" {
			t.Errorf("password %q: no minimum length in %+v", password, converted.ErrorParams)
		}
	}
	if !sessionAuth(t, booking.key).IsTemporary {
		t.Error("account was converted without a valid password")
	}
}

func TestConvertWithChosenPasswordNeedsOnlyConfirmation(t *testing.T) {
	booking := bookAnonymously(t)
	_, key := setPassword(t, booking.key, crypt.Key(booking.id), chosenPassword)

	converted, _ := postConvert(t, anonymousEmail, key, "")

	if !converted.Success {
		t.Fatalf("conversion failed: %q (%q)", converted.Error, converted.ErrorCode)
	}
	if sessionAuth(t, key).IsTemporary {
		t.Error("account still temporary after conversion")
	}
	if !canLogIn(t, chosenPassword) {
		t.Error("the chosen password no longer works")
	}
}

func TestConvertOfNormalAccountIsRefused(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "member@example.com")

	converted, _ := postConvert(t, "member@example.com", key, "another-password")

	if converted.Success || converted.ErrorCode != errcode.NotTemporary {
		t.Errorf("expected %q, got %+v", errcode.NotTemporary, converted)
	}
	if !postAPI[ware.Authentication](t, loginUser, loginBody("member@example.com", cookieTestPassword)).Authenticated {
		t.Error("the account's password changed")
	}
}

// User B, logged in, sends temporary user A's email. The conversion is
// refused like any other authentication failure, and A is untouched.
func TestConvertOfAnotherAccountIsRejected(t *testing.T) {
	booking := bookAnonymously(t)
	attackerKey := cookieTestUser(t, "attacker-b@example.com")

	converted, _ := postConvert(t, anonymousEmail, attackerKey, "taken-over-password")

	if converted.Success || converted.ErrorCode != errcode.AuthFailed {
		t.Errorf("expected %q, got %+v", errcode.AuthFailed, converted)
	}
	if !sessionAuth(t, booking.key).IsTemporary {
		t.Error("victim's account was converted")
	}
	if !canLogIn(t, crypt.Key(booking.id)) {
		t.Error("victim can no longer log in with the reservation ID")
	}
}

func TestConvertWithStaleSessionIsRejected(t *testing.T) {
	booking := bookAnonymously(t)
	if err := state.RemoveSession(booking.key); err != nil {
		t.Fatalf("RemoveSession: %v", err)
	}

	converted, _ := postConvert(t, anonymousEmail, booking.key, chosenPassword)

	if converted.Success || converted.ErrorCode != errcode.AuthFailed {
		t.Errorf("expected %q, got %+v", errcode.AuthFailed, converted)
	}
	client, _ := state.GetClientByEmail(anonymousEmail)
	if !client.IsTemporary {
		t.Error("account was converted through a stale session")
	}
}

func TestConvertValidatesRequest(t *testing.T) {
	booking := bookAnonymously(t)
	long := make([]byte, 129)
	for i := range long {
		long[i] = 'x'
	}

	response := callHandler(convertAccount, "/api/user/convert", utils.UnloadJSON(ware.ConvertAccountRequest{
		User:        anonymousEmail,
		SessionKey:  booking.key,
		Fingerprint: "0.0.0.0",
		NewPassword: crypt.Key(long),
	}))

	if response.Code != 400 {
		t.Errorf("expected 400 for an over-long password, got %d: %s", response.Code, response.Body.String())
	}
}
