# 03: Server-issued HttpOnly session cookie (F-05)

**What to build:** The session cookie can no longer be read by JavaScript. Today the server returns the session key in JSON bodies and the client writes it to `document.cookie`, so it cannot be `HttpOnly` and is never `Secure`. After this ticket, the server sets the cookie itself every time it creates or rotates a session: login, register, anonymous reserve, and password change. The cookie is:

`Set-Cookie: sessionKey=…; HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=<session lifetime>`

Logout clears it with an expiring `Set-Cookie`. Session keys no longer appear in any response body. The client stops writing or clearing the session cookie. It works out whether the user is logged in from the existing session-auth endpoint, not by reading the cookie.

A config setting allows `Secure` to be switched off, and it is documented as for local development over plain HTTP only. By default, `Secure` is on.

**No idle timeout** is added. Session lifetime stays as it is.

**Blocked by:** 02 (kept sequential for a linear history).

**Status:** resolved

- [x] Login, register, anonymous reserve and password change responses carry a `Set-Cookie` for `sessionKey` with `HttpOnly`, `Secure` (unless disabled by config), `SameSite=Lax`, `Path=/` and a `Max-Age` equal to the session lifetime.
- [x] Logout responds with a `Set-Cookie` that clears `sessionKey`, and the server ends the session.
- [x] No API response body contains a session key. The `SessionKey`/`Session` fields are removed from the response types on both server and client.
- [x] The client no longer sets or clears the `sessionKey` cookie. Login, logout, register, anonymous reservation, password change, and staying logged in across a page reload all still work in the browser.
- [x] The config setting that disables `Secure` defaults to off, and the configuration docs say it is for local development only.
- [x] Server tests check the cookie attributes on each session-creating endpoint and the clearing cookie on logout. Client tests no longer depend on reading the session cookie.

## Comments

- Resolved: the HTTP layer sets `sessionKey` (`HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=MAX_SESSION_AGE`) whenever a response carries a new or rotated session and clears it on every logout; session fields are `json:"-"` on the server and gone from client types; `INSECURE_SESSION_COOKIE` (default `false`, local dev only) drops `Secure`.
