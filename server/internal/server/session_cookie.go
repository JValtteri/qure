package server

import (
	"net/http"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
)

// Cookie names. This is the one place they are defined.
//
// In the default (secure) mode the names carry browser-enforced prefixes:
// a browser only accepts a __Host- cookie that is Secure, has Path=/ and no
// Domain, and a __Secure- cookie that is Secure. So a sibling subdomain or
// a page served over plain HTTP cannot plant or overwrite them (cookie
// tossing, session fixation). The server reads only the name for the
// current mode: accepting the plain name as well would let a planted plain
// cookie bypass that protection.
//
// A prefixed cookie must be Secure, so with INSECURE_SESSION_COOKIE (local
// development over plain HTTP) the plain names are used instead.
const (
	secureSessionCookieName   = "__Host-sessionKey"
	insecureSessionCookieName = "sessionKey"

	// The trusted-device cookie is scoped to the login path, so it cannot
	// use __Host- (which requires Path=/).
	secureTrustedDeviceCookieName   = "__Secure-trustedDevice"
	insecureTrustedDeviceCookieName = "trustedDevice"

	// trustedDeviceCookiePath limits the trusted-device cookie to login
	// requests; no other request needs it.
	trustedDeviceCookiePath = "/api/user/login"
)

func insecureCookies() bool {
	return c.GetConfig().INSECURE_SESSION_COOKIE
}

// sessionCookieName is the session cookie's name in the current mode.
func sessionCookieName() string {
	if insecureCookies() {
		return insecureSessionCookieName
	}
	return secureSessionCookieName
}

// trustedDeviceCookieName is the trusted-device cookie's name in the
// current mode.
func trustedDeviceCookieName() string {
	if insecureCookies() {
		return insecureTrustedDeviceCookieName
	}
	return secureTrustedDeviceCookieName
}

// newSessionCookie builds the session cookie. It is HttpOnly so scripts
// cannot read it, and Secure unless INSECURE_SESSION_COOKIE is set for local
// development over plain HTTP. It has Path=/ and no Domain, as __Host-
// requires. A negative maxAge clears the cookie.
func newSessionCookie(name string, value crypt.Key, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    string(value),
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   !insecureCookies(),
		SameSite: http.SameSiteLaxMode,
	}
}

// setIssuedSessionCookie sets the session cookie when the response carries a
// session key other than the one the request came with: a new or rotated
// session. It must run before the body is written.
func setIssuedSessionCookie(w http.ResponseWriter, presented crypt.Key, response any) {
	issuer, ok := response.(ware.SessionIssuer)
	if !ok {
		return
	}
	key := issuer.IssuedSession()
	if key == "" || key == presented {
		return
	}
	http.SetCookie(w, newSessionCookie(sessionCookieName(), key, int(c.GetConfig().MAX_SESSION_AGE)))
}

// setTrustedDeviceCookie sets the trusted-device cookie a successful login
// issued; it does nothing when token is empty. Like the session cookie it is
// HttpOnly and Secure unless INSECURE_SESSION_COOKIE is set. It is
// SameSite=Strict, because only the login form, on this site, needs it.
func setTrustedDeviceCookie(w http.ResponseWriter, token string) {
	if token == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     trustedDeviceCookieName(),
		Value:    token,
		Path:     trustedDeviceCookiePath,
		MaxAge:   int(ware.TrustedDeviceMaxAge().Seconds()),
		HttpOnly: true,
		Secure:   !insecureCookies(),
		SameSite: http.SameSiteStrictMode,
	})
}

// clearSessionCookie tells the browser to drop the session cookie.
func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, newSessionCookie(sessionCookieName(), "", -1))
}

// clearLegacySessionCookie, in the default mode, tells the browser to drop a
// session cookie left over under the plain name from before the __Host-
// prefix. In insecure mode the plain name is the live cookie, so it does
// nothing.
func clearLegacySessionCookie(w http.ResponseWriter) {
	if insecureCookies() {
		return
	}
	http.SetCookie(w, newSessionCookie(insecureSessionCookieName, "", -1))
}
