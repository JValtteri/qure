# 05: Login doesn't reveal which accounts exist; per-account throttling (F-07, part 1)

**What to build:** Login response time no longer shows whether an email has an account, and repeated failed logins against one account are slowed down.

Today, login returns at once for an unknown email but runs Argon2id for a known one. After this ticket, an unknown email is compared against a fixed dummy Argon2id hash, so both paths do the same work and return the same generic error. Failed logins for unknown emails are handled in the same way as failed logins for known ones.

Add per-account failure throttling: after a small number of consecutive failed logins for one account, further attempts for that account are refused (without running Argon2id) for a back-off period that grows with repeated failures. A successful login resets the counter. The throttle does not lock the account out permanently, and it is kept in memory only.

**Blocked by:** 04 (login and session code changed in 03 and 04; kept sequential for a linear history).

**Status:** resolved

- [x] Login with an unknown email runs one Argon2id comparison and returns the same error code and message as a wrong password for a known email.
- [x] After N consecutive failures for one account (N configurable, with a sensible default), further attempts within the back-off window are rejected without a password comparison, even with the correct password.
- [x] The back-off window grows with repeated failures up to a cap, and a successful login after the window resets the counter.
- [x] Throttling one account does not affect logins to other accounts.
- [x] Throttle state is bounded in size and cleaned up, so it cannot be grown without limit by trying random emails.
- [x] Tests cover the unknown/known parity (same response, hash work done), throttling, back-off and reset. They pass with `-race`.

## Comments

- Resolved on branch sa-05: unknown emails are compared against a dummy Argon2id hash, and a new in-memory, size-bounded per-email throttle (server/internal/throttle, `LOGIN_THROTTLE_*` settings) refuses logins during a back-off window that doubles up to a cap.
