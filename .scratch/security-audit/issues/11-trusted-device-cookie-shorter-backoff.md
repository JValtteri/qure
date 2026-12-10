# 11: Trusted-device cookie; shorter login back-off (F-07 follow-up)

**What to build:** A user whose account is under a password-guessing attack can still log in from a browser they've logged in from before, and lockouts are shorter.

Today the per-account login throttle (tickets 05 and 09) lets anyone who knows an email lock that account out for up to 15 minutes, even for the real user with the right password. This follows OWASP's "device cookie" defence:

- **Issuing:** after a successful login, the server sets a trusted-device cookie in that browser. It is `HttpOnly`, `Secure` (unless `INSECURE_SESSION_COOKIE` is set), `SameSite=Strict`, and scoped to the login endpoint's path, so it is only sent with login requests. It names the account by client ID (not email), carries a random nonce and an issue time, and is signed with an HMAC using a server secret (the persisted fingerprint secret or a separate one). Lifetime is configurable (`TRUSTED_DEVICE_DAYS`, default 90).
- **Using:** a login that presents a valid, unexpired device cookie for the account being logged into skips the per-account lockout. Instead, it has its own small failure allowance per device cookie (configurable, default 3 consecutive failures, then the normal doubling back-off). An attacker without the cookie still hits the account's throttle. A stolen device cookie gives very few guesses. A device cookie that is invalid, expired, tampered with, or for another account is ignored and the login takes the normal path.
- **Revoking:** a password change (own or admin reset) and account deletion invalidate the account's existing device cookies, for example through a per-client counter included in the signature. A successful login with a stale cookie gets a fresh one.
- **Full table:** refusals because the account throttle's table is full must not affect logins that present a valid device cookie.

**Shorter wait:** the default `LOGIN_THROTTLE_MAX_SECONDS` drops from 900 to 300 (5 minutes). With the forget time at four times that, the longest full-table refusal also drops from 60 to 20 minutes.

Login responses keep their privacy properties: wrong password and unknown email stay byte-identical, and so do throttled known and unknown emails. The device cookie never reveals the account's email.

**Blocked by:** 10 (kept sequential for a linear history).

**Status:** resolved

- [x] A successful login sets the device cookie with the attributes above. Failed and throttled logins don't set it.
- [x] With the account locked out by failed attempts from elsewhere, a login with a valid device cookie for that account and the correct password succeeds.
- [x] Failures with a valid device cookie are throttled per device cookie after the configured allowance, and they don't count against the account's own throttle.
- [x] A tampered, expired or other-account device cookie is ignored: the login behaves exactly as if no cookie were sent.
- [x] After a password change, admin password reset or account deletion, old device cookies no longer bypass the lockout.
- [x] A full account-throttle table doesn't refuse logins that carry a valid device cookie.
- [x] Default `LOGIN_THROTTLE_MAX_SECONDS` is 300. New settings are documented in doc/configuration.md, and the Login Throttle section explains the device cookie and the new full-table worst case.
- [x] Loading an older db.gob still works (new persisted fields default safely).
- [x] Server tests (injected clock, no sleeps) cover the above. If the client needs no change, say so in the resolution note.

## Comments

Resolved in sa-11: signed `trustedDevice` cookie (new package `trusteddevice`, per-cookie throttle in `middleware.LoginWithDevice`) bound to the account's password hash for revocation, so no new persisted fields (older db.gob loads unchanged); default back-off cap 300s; the client needed no change.
