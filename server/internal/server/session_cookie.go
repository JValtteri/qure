package server

import (
	"net/http"

	c "github.com/JValtteri/qure/server/internal/config"
	"github.com/JValtteri/qure/server/internal/crypt"
	ware "github.com/JValtteri/qure/server/internal/middleware"
)

const sessionCookieName = "sessionKey"

// newSessionCookie builds the session cookie. It is HttpOnly so scripts
// cannot read it, and Secure unless INSECURE_SESSION_COOKIE is set for local
// development over plain HTTP. A negative maxAge clears the cookie.
func newSessionCookie(value crypt.Key, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:		sessionCookieName,
		Value:		string(value),
		Path:		"/",
		MaxAge:		maxAge,
		HttpOnly:	true,
		Secure:		!c.GetConfig().INSECURE_SESSION_COOKIE,
		SameSite:	http.SameSiteLaxMode,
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
	http.SetCookie(w, newSessionCookie(key, int(c.GetConfig().MAX_SESSION_AGE)))
}

const (
	trustedDeviceCookieName = "trustedDevice"
	// trustedDeviceCookiePath limits the trusted-device cookie to login
	// requests; no other request needs it.
	trustedDeviceCookiePath = "/api/user/login"
)

// setTrustedDeviceCookie sets the trusted-device cookie a successful login
// issued; it does nothing when token is empty. Like the session cookie it is
// HttpOnly and Secure unless INSECURE_SESSION_COOKIE is set. It is
// SameSite=Strict, because only the login form, on this site, needs it.
func setTrustedDeviceCookie(w http.ResponseWriter, token string) {
	if token == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:		trustedDeviceCookieName,
		Value:		token,
		Path:		trustedDeviceCookiePath,
		MaxAge:		int(ware.TrustedDeviceMaxAge().Seconds()),
		HttpOnly:	true,
		Secure:		!c.GetConfig().INSECURE_SESSION_COOKIE,
		SameSite:	http.SameSiteStrictMode,
	})
}

// clearSessionCookie tells the browser to drop the session cookie.
func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, newSessionCookie("", -1))
}
