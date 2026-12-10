# 09: Tell a throttled user to try again later

**What to build:** When a login is refused by the per-account login throttle (ticket 05), the user is told that there have been too many login attempts and when they can try again. Today a throttled login looks exactly like a wrong password, so a user who types the right password while locked out has no idea why it fails.

This doesn't reveal which emails have accounts: the throttle counts failures per email *as typed*, whether or not an account exists. An unknown email that has failed too often gets the same "too many attempts" reply as a real account. The replies that must stay identical are now:

- a wrong password for a known email, and a login with an unknown email (identical, as before);
- a throttled known email, and a throttled unknown email (identical, new).

The throttled reply carries a distinct error code and the number of seconds until the next attempt is allowed. When the throttle's table is full and an untracked email is refused, the reply uses the same code, with a retry time based on when the oldest tracked entry will be forgotten (or a fixed, documented fallback).

The client shows a translated message on the login form, such as "Too many login attempts. Try again in 3 minutes.", rounded up to whole minutes (seconds when under a minute). The message appears in every supported locale.

**Blocked by:** 08 and the code review fixes (2adf085).

**Status:** resolved

- [x] A login refused by the throttle returns a distinct error code and a retry-after value in seconds; a wrong password still returns the existing generic failure.
- [x] The throttled reply for an unknown email is byte-identical to the one for a known email in the same throttle state.
- [x] The wrong-password and unknown-email replies remain byte-identical (ticket 05 tests still pass).
- [x] A refusal because the table is full uses the same error code with a sensible retry-after.
- [x] No session cookie is set on a throttled reply.
- [x] The login form shows the translated "too many attempts, try again in …" message in en, fi and sv; the retry time is computed from the reply, not hardcoded (timezone rule in AGENTS.md).
- [x] doc/configuration.md (Login Throttle) no longer says a refused login looks like a wrong password.
- [x] Server and client tests cover the above.

## Comments

- Resolved on sa-09: throttle.Reserve returns the retry time; Login replies `too_many_attempts` with ErrorParams.seconds (rounded up; full table uses time until the oldest entry is forgotten); login form shows the translated wait in en/fi/sv.
