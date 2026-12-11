package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/state"
	"github.com/JValtteri/qure/server/internal/utils"
)

const cookieTestPassword = crypt.Key("password")

func resetCookieTestState(t *testing.T) {
	t.Helper()
	state.ResetEvents()
	state.ResetClients()
	t.Cleanup(func() {
		state.ResetEvents()
		state.ResetClients()
	})
}

func cookieTestUser(t *testing.T, email string) crypt.Key {
	t.Helper()
	_, key, err := state.NewClientWithSession("guest", email, cookieTestPassword, crypt.HashFingerprint("0.0.0.0"))
	if err != nil {
		t.Fatalf("NewClientWithSession: %v", err)
	}
	return key
}

// sessionCookieOf returns the single sessionKey cookie the response sets.
func sessionCookieOf(t *testing.T, response *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	var found *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name != sessionCookieName() {
			continue
		}
		if found != nil {
			t.Fatalf("more than one sessionKey cookie: %v", response.Header().Values("Set-Cookie"))
		}
		found = cookie
	}
	if found == nil {
		t.Fatalf("no sessionKey cookie set; headers: %v, body: %s", response.Header(), response.Body.String())
	}
	return found
}

func assertNoSessionCookie(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookieName() {
			t.Errorf("unexpected sessionKey cookie: %v", response.Header().Values("Set-Cookie"))
		}
	}
}

// assertIssuedSessionCookie checks the cookie attributes and that the value
// is a live session. It returns the session key.
func assertIssuedSessionCookie(t *testing.T, response *httptest.ResponseRecorder, wantSecure bool) crypt.Key {
	t.Helper()
	cookie := sessionCookieOf(t, response)
	raw := response.Header().Get("Set-Cookie")
	if cookie.Value == "" {
		t.Fatalf("empty session cookie: %q", raw)
	}
	if !cookie.HttpOnly {
		t.Errorf("cookie is not HttpOnly: %q", raw)
	}
	if cookie.Secure != wantSecure {
		t.Errorf("cookie Secure = %v, want %v: %q", cookie.Secure, wantSecure, raw)
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie is not SameSite=Lax: %q", raw)
	}
	if cookie.Path != "/" {
		t.Errorf("cookie path = %q, want /: %q", cookie.Path, raw)
	}
	if want := int(c.GetConfig().MAX_SESSION_AGE); cookie.MaxAge != want {
		t.Errorf("cookie Max-Age = %d, want %d: %q", cookie.MaxAge, want, raw)
	}
	key := crypt.Key(cookie.Value)
	if _, found := state.GetClientBySession(key); !found {
		t.Errorf("cookie value is not a live session")
	}
	assertBodyHasNoSessionKey(t, response, key)
	return key
}

func assertBodyHasNoSessionKey(t *testing.T, response *httptest.ResponseRecorder, keys ...crypt.Key) {
	t.Helper()
	body := response.Body.String()
	for _, field := range []string{`"SessionKey"`, `"Session"`} {
		if strings.Contains(body, field) {
			t.Errorf("response body has a %s field: %s", field, body)
		}
	}
	for _, key := range keys {
		if key != "" && strings.Contains(body, string(key)) {
			t.Errorf("response body contains the session key: %s", body)
		}
	}
}

func loginBody(email string, password crypt.Key) string {
	return utils.UnloadJSON(ware.LoginRequest{User: email, Password: password, Fingerprint: "0.0.0.0"})
}

func TestLoginSetsSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "cookie-login@example.com")

	response := callHandler(loginUser, "/api/user/login", loginBody("cookie-login@example.com", cookieTestPassword))

	assertIssuedSessionCookie(t, response, true)
}

func TestRegisterSetsSessionCookie(t *testing.T) {
	resetCookieTestState(t)

	response := callHandler(registerUser, "/api/user/register", utils.UnloadJSON(ware.RegisterRequest{
		User: "cookie-register@example.com", Password: cookieTestPassword, Fingerprint: "0.0.0.0",
	}))

	assertIssuedSessionCookie(t, response, true)
}

func TestAnonymousReserveSetsSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	eventID := httpOwnershipEvent(t, 2300000021, httpOwnSlot)

	response := callHandler(makeReservation, "/api/user/reserve",
		reserveRequest("", "cookie-anonymous@example.com", 1, eventID, ""))

	key := assertIssuedSessionCookie(t, response, true)
	if client, _ := state.GetClientBySession(key); client.Email != "cookie-anonymous@example.com" {
		t.Errorf("cookie session belongs to %q", client.Email)
	}
}

func TestPasswordChangeSetsRotatedSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	oldKey := cookieTestUser(t, "cookie-change@example.com")

	response := callHandler(changePassword, "/api/user/change", utils.UnloadJSON(ware.PasswordChangeRequest{
		User:        "cookie-change@example.com",
		SessionKey:  oldKey,
		Fingerprint:   "0.0.0.0",
		Password:    cookieTestPassword,
		NewPassword: crypt.Key("new-password"),
	}))

	newKey := assertIssuedSessionCookie(t, response, true)
	if newKey == oldKey {
		t.Errorf("password change did not rotate the session")
	}
	assertBodyHasNoSessionKey(t, response, oldKey)
}

func TestInsecureSessionCookieSettingDropsSecure(t *testing.T) {
	resetCookieTestState(t)
	t.Cleanup(c.SetInsecureSessionCookieForTest(true))
	cookieTestUser(t, "cookie-insecure@example.com")

	response := callHandler(loginUser, "/api/user/login", loginBody("cookie-insecure@example.com", cookieTestPassword))

	assertIssuedSessionCookie(t, response, false)
}

func TestFailedLoginSetsNoSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "cookie-wrong@example.com")

	response := callHandler(loginUser, "/api/user/login", loginBody("cookie-wrong@example.com", "wrong-password"))

	assertNoSessionCookie(t, response)
}

func TestLogoutClearsSessionCookieAndEndsSession(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "cookie-logout@example.com")
	request := httptest.NewRequest(http.MethodPost, "/api/user/logout", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName(), Value: string(key)})
	response := httptest.NewRecorder()

	logoutUser(response, request)

	cookie := sessionCookieOf(t, response)
	raw := response.Header().Get("Set-Cookie")
	if cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("logout cookie does not clear the session: %q", raw)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Errorf("logout cookie attributes differ from the session cookie: %q", raw)
	}
	if _, found := state.GetClientBySession(key); found {
		t.Errorf("logout did not end the session")
	}
	assertBodyHasNoSessionKey(t, response, key)
}

// Deleting one's own account ends its sessions, so the browser is told to
// drop the cookie, as on logout. (A failed deletion sets no cookie: see
// TestDeleteAccountErrorsDoNotConfirmTheUser.)
func TestSelfDeletionClearsSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "cookie-delete@example.com")
	body := utils.UnloadJSON(ware.EnhancedUserRequest{
		User: "cookie-delete@example.com", SessionKey: key, Fingerprint: "0.0.0.0",
		Password: cookieTestPassword,
	})

	response := callHandler(deleteUser, "/api/user/delete", body)

	if response.Code != http.StatusOK {
		t.Fatalf("delete: status %d, body %s", response.Code, response.Body.String())
	}
	cookie := sessionCookieOf(t, response)
	if cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("self-deletion does not clear the session cookie: %q", response.Header().Get("Set-Cookie"))
	}
	if _, found := state.GetClientByEmail("cookie-delete@example.com"); found {
		t.Errorf("account was not deleted")
	}
}

// Endpoints that reuse the caller's session neither echo it in the body nor
// set it again.
func TestExistingSessionIsNotEchoed(t *testing.T) {
	resetCookieTestState(t)
	eventID := httpOwnershipEvent(t, 2300000022, httpOwnSlot)
	key := cookieTestUser(t, "cookie-existing@example.com")

	auth := callHandler(authenticateSession, "/api/session/auth",
		utils.UnloadJSON(ware.AuthenticateRequest{SessionKey: key}))
	reserve := callHandler(makeReservation, "/api/user/reserve",
		reserveRequest(key, "cookie-existing@example.com", 1, eventID, ""))
	made := readReservationResponse(t, reserve)
	amend := callHandler(editReservation, "/api/user/amend", ownReserveBody(key, 2, eventID, httpOwnSlot, made.Id))
	list := callHandler(userReservations, "/api/user/list",
		utils.UnloadJSON(ware.UserReservationsRequest{SessionKey: key}))
	cancel := callHandler(cancelReservation, "/api/user/cancel", ownReserveBody(key, 0, eventID, httpOwnSlot, made.Id))

	for name, response := range map[string]*httptest.ResponseRecorder{
		"auth": auth, "reserve": reserve, "amend": amend, "list": list, "cancel": cancel,
	} {
		t.Run(name, func(t *testing.T) {
			if response.Code != http.StatusOK {
				t.Fatalf("status %d: %s", response.Code, response.Body.String())
			}
			assertNoSessionCookie(t, response)
			assertBodyHasNoSessionKey(t, response, key)
		})
	}
	if !strings.Contains(auth.Body.String(), `"Authenticated":true`) {
		t.Errorf("session did not authenticate: %s", auth.Body.String())
	}
	if !strings.Contains(list.Body.String(), string(made.Id)) {
		t.Errorf("reservation list is missing the reservation: %s", list.Body.String())
	}
}
