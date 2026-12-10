package server

import (
	"net/http/httptest"
	"testing"

	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

func postPasswordChange(user string, key crypt.Key, current crypt.Key) *httptest.ResponseRecorder {
	return callHandler(changePassword, "/api/user/change", utils.UnloadJSON(ware.PasswordChangeRequest{
		User:        user,
		SessionKey:  key,
		Fingerprint: "0.0.0.0",
		Password:    current,
		NewPassword: crypt.Key("taken-over-password"),
	}))
}

// User B, logged in, sends user A's email and A's correct current password.
// The change is refused with the same answer as a wrong password, and A's
// password and session are untouched.
func TestPasswordChangeOfAnotherAccountIsRejected(t *testing.T) {
	resetCookieTestState(t)
	victimKey := cookieTestUser(t, "victim-a@example.com")
	attackerKey := cookieTestUser(t, "attacker-b@example.com")

	foreign := postPasswordChange("victim-a@example.com", attackerKey, cookieTestPassword)
	wrongPassword := postPasswordChange("attacker-b@example.com", attackerKey, crypt.Key("not-my-password"))

	assertSameResponse(t, foreign, wrongPassword)
	if foreign.Code != 200 {
		t.Fatalf("unexpected status %d: %s", foreign.Code, foreign.Body.String())
	}
	if !postAPI[ware.Authentication](t, loginUser, loginBody("victim-a@example.com", cookieTestPassword)).Authenticated {
		t.Error("victim can no longer log in with their own password")
	}
	if postAPI[ware.Authentication](t, loginUser, loginBody("victim-a@example.com", "taken-over-password")).Authenticated {
		t.Error("attacker's password works on the victim's account")
	}
	if _, err := state.ResumeSession(victimKey, "0.0.0.0"); err != nil {
		t.Errorf("victim's session was ended: %v", err)
	}
}

func TestPasswordChangeOfOwnAccountStillWorks(t *testing.T) {
	resetCookieTestState(t)
	oldKey := cookieTestUser(t, "owner-a@example.com")

	response := postPasswordChange("owner-a@example.com", oldKey, cookieTestPassword)

	newKey := assertIssuedSessionCookie(t, response, true)
	if newKey == oldKey {
		t.Error("session was not rotated")
	}
	if _, err := state.ResumeSession(oldKey, "0.0.0.0"); err == nil {
		t.Error("old session still valid after the change")
	}
	if !postAPI[ware.Authentication](t, loginUser, loginBody("owner-a@example.com", "taken-over-password")).Authenticated {
		t.Error("cannot log in with the new password")
	}
}
