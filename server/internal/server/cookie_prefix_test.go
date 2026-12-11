package server

import (
	"bytes"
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

// The cookie names a browser sees. In the default (secure) mode the
// prefixes make browsers refuse the cookies unless they are Secure (and, for
// __Host-, Path=/ with no Domain), so a sibling subdomain or a plain-HTTP
// page cannot plant or overwrite them.
const (
	hostSessionCookie  = "__Host-sessionKey"
	plainSessionCookie = "sessionKey"
	secureDeviceCookie = "__Secure-trustedDevice"
	plainDeviceCookie  = "trustedDevice"
)

func cookiesNamed(response *httptest.ResponseRecorder, name string) []*http.Cookie {
	var found []*http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == name {
			found = append(found, cookie)
		}
	}
	return found
}

func onlyCookieNamed(t *testing.T, response *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	found := cookiesNamed(response, name)
	if len(found) != 1 {
		t.Fatalf("want one %s cookie, got %d; Set-Cookie: %v", name, len(found), response.Header().Values("Set-Cookie"))
	}
	return found[0]
}

func rawSetCookie(response *httptest.ResponseRecorder, name string) string {
	for _, raw := range response.Header().Values("Set-Cookie") {
		if strings.HasPrefix(raw, name+"=") {
			return raw
		}
	}
	return ""
}

func assertClearsCookie(t *testing.T, response *httptest.ResponseRecorder, name string) {
	t.Helper()
	cookie := onlyCookieNamed(t, response, name)
	if cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("%s cookie is not cleared: %q", name, rawSetCookie(response, name))
	}
}

// authenticatesWithCookie asks /api/session/auth whether the session key,
// sent only as a cookie with the given name, authenticates.
func authenticatesWithCookie(t *testing.T, name string, key crypt.Key) bool {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/session/auth", nil)
	request.AddCookie(&http.Cookie{Name: name, Value: string(key)})
	response := httptest.NewRecorder()
	authenticateSession(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("auth: status %d, body %s", response.Code, response.Body.String())
	}
	return strings.Contains(response.Body.String(), `"Authenticated":true`)
}

func logoutWithCookie(name string, key crypt.Key) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/user/logout", nil)
	request.AddCookie(&http.Cookie{Name: name, Value: string(key)})
	response := httptest.NewRecorder()
	logoutUser(response, request)
	return response
}

func deleteWithCookie(name string, key crypt.Key, email string) *httptest.ResponseRecorder {
	body := utils.UnloadJSON(ware.EnhancedUserRequest{User: email, Password: cookieTestPassword})
	request := httptest.NewRequest(http.MethodPost, "/api/user/delete", bytes.NewBufferString(body))
	request.AddCookie(&http.Cookie{Name: name, Value: string(key)})
	response := httptest.NewRecorder()
	deleteUser(response, request)
	return response
}

// --- Default (secure) mode ---

func TestDefaultModeSessionCookieIsHostPrefixed(t *testing.T) {
	resetCookieTestState(t)
	cookieTestUser(t, "host-login@example.com")
	eventID := httpOwnershipEvent(t, 2300000131, httpOwnSlot)

	responses := map[string]*httptest.ResponseRecorder{
		"login": callHandler(loginUser, "/api/user/login", loginBody("host-login@example.com", cookieTestPassword)),
		"register": callHandler(registerUser, "/api/user/register", utils.UnloadJSON(ware.RegisterRequest{
			User: "host-register@example.com", Password: cookieTestPassword, Fingerprint: "0.0.0.0",
		})),
		"anonymous reserve": callHandler(makeReservation, "/api/user/reserve",
			reserveRequest("", "host-anonymous@example.com", 1, eventID, "")),
	}
	for name, response := range responses {
		t.Run(name, func(t *testing.T) {
			cookie := onlyCookieNamed(t, response, hostSessionCookie)
			raw := rawSetCookie(response, hostSessionCookie)
			if cookie.Value == "" {
				t.Fatalf("empty session cookie: %q", raw)
			}
			if !cookie.Secure || cookie.Path != "/" || cookie.Domain != "" || strings.Contains(strings.ToLower(raw), "domain=") {
				t.Errorf("__Host- cookie needs Secure, Path=/ and no Domain: %q", raw)
			}
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Errorf("cookie is not HttpOnly and SameSite=Lax: %q", raw)
			}
			if want := int(c.GetConfig().MAX_SESSION_AGE); cookie.MaxAge != want {
				t.Errorf("cookie Max-Age = %d, want %d: %q", cookie.MaxAge, want, raw)
			}
			if _, found := state.GetClientBySession(crypt.Key(cookie.Value)); !found {
				t.Errorf("cookie value is not a live session")
			}
		})
	}
}

func TestDefaultModeLogoutClearsHostSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "host-logout@example.com")

	response := logoutWithCookie(hostSessionCookie, key)

	assertClearsCookie(t, response, hostSessionCookie)
	cookie := onlyCookieNamed(t, response, hostSessionCookie)
	if !cookie.Secure || cookie.Path != "/" || cookie.Domain != "" {
		t.Errorf("clearing cookie must keep the __Host- attributes: %q", rawSetCookie(response, hostSessionCookie))
	}
	if _, found := state.GetClientBySession(key); found {
		t.Errorf("logout did not end the session")
	}
}

func TestDefaultModeSelfDeletionClearsHostSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "host-delete@example.com")

	response := deleteWithCookie(hostSessionCookie, key, "host-delete@example.com")

	if response.Code != http.StatusOK {
		t.Fatalf("delete: status %d, body %s", response.Code, response.Body.String())
	}
	assertClearsCookie(t, response, hostSessionCookie)
	if _, found := state.GetClientByEmail("host-delete@example.com"); found {
		t.Errorf("account was not deleted")
	}
}

func TestDefaultModeReadsOnlyHostSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "host-read@example.com")

	if authenticatesWithCookie(t, plainSessionCookie, key) {
		t.Errorf("a plain sessionKey cookie authenticated in the default mode")
	}
	if !authenticatesWithCookie(t, hostSessionCookie, key) {
		t.Errorf("the __Host-sessionKey cookie did not authenticate")
	}
}

func TestDefaultModeLoginAndLogoutExpirePlainSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	key := cookieTestUser(t, "host-legacy@example.com")

	login := callHandler(loginUser, "/api/user/login", loginBody("host-legacy@example.com", cookieTestPassword))
	logout := logoutWithCookie(hostSessionCookie, key)

	for name, response := range map[string]*httptest.ResponseRecorder{"login": login, "logout": logout} {
		t.Run(name, func(t *testing.T) {
			assertClearsCookie(t, response, plainSessionCookie)
			if cookie := onlyCookieNamed(t, response, plainSessionCookie); cookie.Path != "/" {
				t.Errorf("legacy cookie must be cleared at Path=/: %q", rawSetCookie(response, plainSessionCookie))
			}
		})
	}
}

// --- Insecure (local development) mode ---

func TestInsecureModeUsesPlainSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	t.Cleanup(c.SetInsecureSessionCookieForTest(true))
	cookieTestUser(t, "plain-login@example.com")

	response := callHandler(loginUser, "/api/user/login", loginBody("plain-login@example.com", cookieTestPassword))

	cookie := onlyCookieNamed(t, response, plainSessionCookie)
	if cookie.Value == "" || cookie.Secure {
		t.Errorf("want a non-Secure plain sessionKey cookie: %q", rawSetCookie(response, plainSessionCookie))
	}
	if found := cookiesNamed(response, hostSessionCookie); len(found) != 0 {
		t.Errorf("insecure mode set a __Host- cookie: %v", response.Header().Values("Set-Cookie"))
	}
}

func TestInsecureModeReadsOnlyPlainSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	t.Cleanup(c.SetInsecureSessionCookieForTest(true))
	key := cookieTestUser(t, "plain-read@example.com")

	if authenticatesWithCookie(t, hostSessionCookie, key) {
		t.Errorf("a __Host-sessionKey cookie authenticated in insecure mode")
	}
	if !authenticatesWithCookie(t, plainSessionCookie, key) {
		t.Errorf("the plain sessionKey cookie did not authenticate in insecure mode")
	}
}

func TestInsecureModeLogoutAndDeletionClearPlainSessionCookie(t *testing.T) {
	resetCookieTestState(t)
	t.Cleanup(c.SetInsecureSessionCookieForTest(true))
	logoutKey := cookieTestUser(t, "plain-logout@example.com")
	deleteKey := cookieTestUser(t, "plain-delete@example.com")

	logout := logoutWithCookie(plainSessionCookie, logoutKey)
	deletion := deleteWithCookie(plainSessionCookie, deleteKey, "plain-delete@example.com")

	for name, response := range map[string]*httptest.ResponseRecorder{"logout": logout, "delete": deletion} {
		t.Run(name, func(t *testing.T) {
			if response.Code != http.StatusOK {
				t.Fatalf("status %d, body %s", response.Code, response.Body.String())
			}
			assertClearsCookie(t, response, plainSessionCookie)
			if found := cookiesNamed(response, hostSessionCookie); len(found) != 0 {
				t.Errorf("insecure mode set a __Host- cookie: %v", response.Header().Values("Set-Cookie"))
			}
		})
	}
}

// --- Trusted-device cookie ---

// deviceTokenAfterLockout logs in once to get a device token, then locks the
// account out with wrong passwords.
func deviceTokenAfterLockout(t *testing.T, email, cookieName string) string {
	t.Helper()
	useTrustedDeviceTestThrottles(t)
	cookieTestUser(t, email)
	login := callLogin(email, string(cookieTestPassword), nil)
	token := onlyCookieNamed(t, login, cookieName).Value
	for range 2 {
		callLogin(email, "wrong-password", nil)
	}
	return token
}

func loginGetsThrough(t *testing.T, email, cookieName, token string) bool {
	t.Helper()
	response := callLogin(email, string(cookieTestPassword), &http.Cookie{Name: cookieName, Value: token})
	return strings.Contains(response.Body.String(), `"Authenticated":true`)
}

func TestDefaultModeTrustedDeviceCookieIsSecurePrefixed(t *testing.T) {
	resetCookieTestState(t)
	email := "secure-device@example.com"
	token := deviceTokenAfterLockout(t, email, secureDeviceCookie)

	if loginGetsThrough(t, email, plainDeviceCookie, token) {
		t.Errorf("a plain trustedDevice cookie was honoured in the default mode")
	}
	if !loginGetsThrough(t, email, secureDeviceCookie, token) {
		t.Errorf("the __Secure-trustedDevice cookie was not honoured")
	}
}

func TestDefaultModeTrustedDeviceCookieAttributes(t *testing.T) {
	resetCookieTestState(t)
	useTrustedDeviceTestThrottles(t)
	cookieTestUser(t, "secure-device-attrs@example.com")

	response := callLogin("secure-device-attrs@example.com", string(cookieTestPassword), nil)

	cookie := onlyCookieNamed(t, response, secureDeviceCookie)
	if !cookie.Secure || cookie.Path != loginPath {
		t.Errorf("want a Secure cookie scoped to %s: %q", loginPath, rawSetCookie(response, secureDeviceCookie))
	}
	if found := cookiesNamed(response, plainDeviceCookie); len(found) != 0 {
		t.Errorf("default mode set a plain trustedDevice cookie: %v", response.Header().Values("Set-Cookie"))
	}
}

func TestInsecureModeTrustedDeviceCookieIsPlain(t *testing.T) {
	resetCookieTestState(t)
	t.Cleanup(c.SetInsecureSessionCookieForTest(true))
	email := "plain-device@example.com"
	token := deviceTokenAfterLockout(t, email, plainDeviceCookie)

	if loginGetsThrough(t, email, secureDeviceCookie, token) {
		t.Errorf("a __Secure-trustedDevice cookie was honoured in insecure mode")
	}
	if !loginGetsThrough(t, email, plainDeviceCookie, token) {
		t.Errorf("the plain trustedDevice cookie was not honoured in insecure mode")
	}
}
