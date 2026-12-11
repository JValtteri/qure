# 13: `__Host-` session cookie with a local-development fallback (F-16, part)

**What to build:** The session cookie is renamed `__Host-sessionKey`. Browsers only accept a `__Host-` cookie that is `Secure`, has `Path=/` and has no `Domain`. So a sibling subdomain, or a page served over plain HTTP, cannot set or overwrite the session cookie (cookie tossing and session fixation). This partly addresses audit finding F-16.

**Local development fallback:** a `__Host-` cookie must be `Secure`, so it can't be used when `INSECURE_SESSION_COOKIE` is on. In that mode only, the server uses the plain name `sessionKey`, as today, so local development over plain HTTP keeps working.

**Reading the cookie:** in the default (secure) mode the server reads **only** `__Host-sessionKey`. Accepting the plain name there would let an attacker who can plant a plain `sessionKey` cookie (from a subdomain or over HTTP) get around the protection. In insecure mode it reads only `sessionKey`.

**Upgrade:** users with a session cookie under the old name are logged out once after the upgrade and log in again. In secure mode, login and logout responses also expire any leftover plain `sessionKey` cookie, so the old cookie doesn't linger.

**Trusted-device cookie:** it is scoped to the login path, so it can't use `__Host-` (which requires `Path=/`). In secure mode it is named `__Secure-trustedDevice` (the `__Secure-` prefix requires only `Secure`), with the same plain-name fallback in insecure mode. Reading follows the same rule as the session cookie. Existing device cookies under the old name stop working once; the next successful login issues a new one.

**Blocked by:** 12 (kept sequential for a linear history).

**Status:** resolved

- [x] In default mode, every session-setting response sets `__Host-sessionKey` with `Secure`, `Path=/`, no `Domain`, `HttpOnly`, `SameSite=Lax` and the session `Max-Age`. Logout and self-deletion clear `__Host-sessionKey`.
- [x] In default mode, a request carrying only a plain `sessionKey` cookie is not authenticated.
- [x] With `INSECURE_SESSION_COOKIE` on, the cookie is the plain `sessionKey` without `Secure`, and a request carrying `__Host-sessionKey` is not authenticated by it.
- [x] In default mode, login and logout responses also expire any plain `sessionKey` cookie.
- [x] The trusted-device cookie is `__Secure-trustedDevice` in default mode and `trustedDevice` in insecure mode, and the server reads only the name for the current mode.
- [x] The cookie names live in one place on the server. The client doesn't depend on the cookie name (confirm, and fix any test or code that does).
- [x] doc/configuration.md (Session Cookie, Trusted Devices) and doc/security.md describe the names, why they matter, the local-development fallback and the one-time logout on upgrade. doc/maintanance.md's "Before updating" notes the one-time logout.
- [x] Server tests cover both modes.

## Comments

- Resolved: cookie names and mode selection live in server/internal/server/session_cookie.go (sessionCookieName/trustedDeviceCookieName, clearLegacySessionCookie on login/logout in secure mode); tests in cookie_prefix_test.go cover both modes; the client never names the cookie, so it needed no change.
