# 04: Authorize enhanced admin actions against one live client

**What to build:** An enhanced admin action is authorized only while the supplied session is still usable and the supplied password and role are still current. GDPR access records name the same user on both successful and failed attempts, and checking credentials does not leave an unused session behind.

**Blocked by:** 02: Keep password checks off the client lock; 03: Delete an account only with a live session and password.

**Status:** resolved
Type: task

- [x] Session validity, expiry, fingerprint, password and role are all checked on the same live client in one transaction.
- [x] A session revoked after the request starts cannot authorize the action, even when the password is correct.
- [x] A password or role change after the request starts cannot authorize the action with the old value.
- [x] GDPR log lines report the same client identity whether the request succeeds or fails.
- [x] No session is created as a side effect of an enhanced admin password check.
- [x] Full backend suite passes with the race detector.

## Answer

Enhanced admin authority compares the password off-lock, then re-checks the live password hash, session, fingerprint (unconditionally) and role in one write lock, and returns the email from that snapshot on both success and failure; no session is created, and `[Unknown]` is reserved for session keys that identify no client.

## Comments

- Merged `prf/04-live-enhanced-admin-authority` (implementer commit `7abed4e784dd535baf0de33dd92365eae67df739`, `7abed4e`) into `post-review-fixes-integration` as merge commit `b885a496cfb8e8e05712cb75dacd533b5e5ec0f7` (`b885a49`); ort combined all four changed files with no conflicts. `enhancedAdminAuthority` now delegates to `state.VerifyEnhancedAdminAuthority`, which compares the password off-lock and then re-checks the live password hash, session identity/expiry/fingerprint and role in one write-locked section, returning the email from that snapshot for both success and failure. Red/green: in an isolated copy with the live re-checks removed (authorizing purely on the initial snapshot), `TestEnhancedAdminAuthorityRejectsRevokedSession` failed with `authorization succeeded with a session revoked after the password check started`, and the password-rotation, role-change, expired-session and wrong-fingerprint tests failed with `got <nil>, want authentication failed`; in a second isolated copy with the error path returning an empty identity, `TestEnhancedAdminActionsUseSameGdprIdentity` failed for all three actions with GDPR record 1 naming `[Unknown]` instead of `gdpr-admin@example.com`. On the merged code all six state authority tests, both middleware authority tests and the full suite pass; interleavings use the `passwordCompared` seam with channels (no fixed sleeps or timeouts). Race: `cd server && go test -race ./... -count=1` passed every package (including state in 20.1s, middleware in 13.9s and server in 12.1s). Caveats: password comparison remains off-lock, so safety depends on the final locked re-checks under the full event -> reservation -> client write lock; a session revoked or a password/role changed mid-check rejects the action with `ErrAuthentication` by design, while a client removed mid-check maps to `ErrClientNotFound`. A completely unknown session key still yields an empty identity, so its GDPR record reads `[Unknown]`. Fingerprint mismatch revokes the session only when `EXTRA_STRICT_SESSIONS` is enabled, as in the existing session code. `passwordCompared` is a package-level test seam, so these tests must stay non-parallel.

- Post-review follow-up: the earlier note applies only to ordinary session resume. Enhanced admin authorization now checks the supplied fingerprint against the stored session fingerprint in its final locked section under the default config too; strict mode still additionally revokes a mismatched session in `authenticateSessionLocked`. `[Unknown]` is reserved for a session key that identifies no client at all: the request supplies no identifiable actor, and the target account is not the actor, so using the target's email would misattribute the access. Once a client is identifiable, the authority check returns its email on both success and every failure path, and `logGdprFormat` documents that distinction. The `passwordCompared` production no-op is retained deliberately: it is the only channel-only seam for pausing between the off-lock comparison and the locked re-check without reaching into state internals, so all tests using it must remain non-parallel.
