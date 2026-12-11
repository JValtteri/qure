package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
	"github.com/JValtteri/qure/server/internal/throttle"
)

const loginPath = "/api/user/login"

// useTrustedDeviceTestThrottles installs an account throttle allowing 2
// failures and a device throttle allowing 2, on one manual clock.
func useTrustedDeviceTestThrottles(t *testing.T) {
	t.Helper()
	clock := &throttledLoginClock{now: time.Unix(3_000_000, 0)}
	settings := throttle.Settings{
		MaxFailures: 2, BaseBackoff: 90 * time.Second, MaxBackoff: 300 * time.Second, MaxEntries: 100,
	}
	t.Cleanup(ware.SetLoginThrottleForTest(throttle.New(settings, clock.Now)))
	t.Cleanup(ware.SetTrustedDevicesForTest(throttle.New(settings, clock.Now), clock.Now, 90*24*time.Hour))
}

// callLogin posts a login, sending deviceCookie as the trusted-device cookie
// when it is not nil.
func callLogin(email, password string, deviceCookie *http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, loginPath, bytes.NewBufferString(loginBody(email, crypt.Key(password))))
	if deviceCookie != nil {
		request.AddCookie(deviceCookie)
	}
	response := httptest.NewRecorder()
	loginUser(response, request)
	return response
}

func trustedDeviceCookieOf(response *httptest.ResponseRecorder) *http.Cookie {
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == trustedDeviceCookieName() {
			return cookie
		}
	}
	return nil
}

func TestLoginSetsTrustedDeviceCookie(t *testing.T) {
	resetCookieTestState(t)
	useTrustedDeviceTestThrottles(t)
	cookieTestUser(t, "device-cookie@example.com")

	response := callLogin("device-cookie@example.com", string(cookieTestPassword), nil)
	cookie := trustedDeviceCookieOf(response)
	if cookie == nil {
		t.Fatalf("successful login set no trustedDevice cookie; headers: %v", response.Header())
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("cookie HttpOnly=%v Secure=%v SameSite=%v, want HttpOnly, Secure, Strict",
			cookie.HttpOnly, cookie.Secure, cookie.SameSite)
	}
	if cookie.Path != loginPath {
		t.Errorf("cookie Path = %q, want %q", cookie.Path, loginPath)
	}
	if want := c.GetConfig().TRUSTED_DEVICE_DAYS * 24 * 60 * 60; cookie.MaxAge != want {
		t.Errorf("cookie MaxAge = %d, want %d", cookie.MaxAge, want)
	}
	if strings.Contains(strings.ToLower(cookie.Value), "device-cookie") || cookie.Value == "" {
		t.Errorf("cookie value %q is empty or reveals the email", cookie.Value)
	}
	assertBodyDoesNotMention(t, response, cookie.Value)
}

// The cookie lives exactly as long as the token it carries is accepted.
func TestTrustedDeviceCookieMaxAgeMatchesTokenLifetime(t *testing.T) {
	resetCookieTestState(t)
	clock := &throttledLoginClock{now: time.Unix(3_000_000, 0)}
	settings := throttle.Settings{MaxFailures: 2, BaseBackoff: time.Second, MaxBackoff: time.Second, MaxEntries: 100}
	t.Cleanup(ware.SetLoginThrottleForTest(throttle.New(settings, clock.Now)))
	t.Cleanup(ware.SetTrustedDevicesForTest(throttle.New(settings, clock.Now), clock.Now, 7*24*time.Hour))
	cookieTestUser(t, "device-maxage@example.com")

	cookie := trustedDeviceCookieOf(callLogin("device-maxage@example.com", string(cookieTestPassword), nil))
	if cookie == nil {
		t.Fatalf("successful login set no trustedDevice cookie")
	}
	if want := 7 * 24 * 60 * 60; cookie.MaxAge != want {
		t.Errorf("cookie MaxAge = %d, want the token lifetime %d", cookie.MaxAge, want)
	}
}

func TestInsecureSessionCookieDropsSecureFromTrustedDeviceCookie(t *testing.T) {
	resetCookieTestState(t)
	useTrustedDeviceTestThrottles(t)
	t.Cleanup(c.SetInsecureSessionCookieForTest(true))
	cookieTestUser(t, "device-insecure@example.com")

	cookie := trustedDeviceCookieOf(callLogin("device-insecure@example.com", string(cookieTestPassword), nil))
	if cookie == nil || cookie.Secure {
		t.Errorf("trustedDevice cookie = %+v, want one without Secure", cookie)
	}
}

func TestFailedAndThrottledLoginsSetNoTrustedDeviceCookie(t *testing.T) {
	resetCookieTestState(t)
	useTrustedDeviceTestThrottles(t)
	cookieTestUser(t, "device-nocookie@example.com")

	for range 2 {
		if cookie := trustedDeviceCookieOf(callLogin("device-nocookie@example.com", "wrong-password", nil)); cookie != nil {
			t.Errorf("failed login set a trustedDevice cookie")
		}
	}
	throttled := callLogin("device-nocookie@example.com", string(cookieTestPassword), nil)
	if !strings.Contains(throttled.Body.String(), "too_many_attempts") {
		t.Fatalf("login not throttled: %s", throttled.Body.String())
	}
	if cookie := trustedDeviceCookieOf(throttled); cookie != nil {
		t.Errorf("throttled login set a trustedDevice cookie")
	}
}

func TestTrustedDeviceCookieLogsInDuringLockout(t *testing.T) {
	resetCookieTestState(t)
	useTrustedDeviceTestThrottles(t)
	cookieTestUser(t, "device-lockout@example.com")
	device := trustedDeviceCookieOf(callLogin("device-lockout@example.com", string(cookieTestPassword), nil))
	for range 2 {
		callLogin("device-lockout@example.com", "wrong-password", nil)
	}

	withCookie := callLogin("device-lockout@example.com", string(cookieTestPassword), device)
	assertIssuedSessionCookie(t, withCookie, true)
	if fresh := trustedDeviceCookieOf(withCookie); fresh == nil || fresh.Value == device.Value {
		t.Errorf("login with a trusted device did not set a fresh trustedDevice cookie")
	}
	withoutCookie := callLogin("device-lockout@example.com", string(cookieTestPassword), nil)
	if !strings.Contains(withoutCookie.Body.String(), "too_many_attempts") {
		t.Errorf("login without the cookie = %s, want throttled", withoutCookie.Body.String())
	}
}
