# 03: Delete an account only with a live session and password

**What to build:** A user-deletion request is authorized against the same live client that is deleted. A concurrent logout, session rotation or password change cannot leave an account deleted on the strength of a credential that was already invalid when deletion happened.

**Blocked by:** 02: Keep password checks off the client lock.

**Status:** resolved
Type: task

- [x] Session validity, password verification and account deletion are decided against one consistent view of the client.
- [x] If the session is revoked or expires after the request starts, the account is not deleted.
- [x] If the password changes after the request starts, the account is not deleted on the old password.
- [x] Tests cover both stale-session and stale-password deletion attempts under concurrent load.
- [x] Full backend suite passes with the race detector.

## Answer

Account deletion uses one state-owned credentials bundle and authorizes against one live client: password hash, email binding and session identity/validity are re-checked under the full lock before reservations, sessions and indexes are removed.

## Comments

- Merged `prf/03-delete-account-with-live-credentials` (implementer commit `745eb49`) into `post-review-fixes-integration` as merge commit `15cf3889c708636f15b3e556d142614da90cb729` (`15cf388`); ort combined all five changed files with no conflicts. Red/green: in an isolated copy, removing the locked hash re-check from `RemoveClientWithCredentials` made `TestRemoveClientWithCredentialsRejectsRotatedPassword` fail with `delete attempt 0: got <nil>, want authentication failed`; removing the locked session re-check made `TestRemoveClientWithCredentialsRejectsRevokedSession` and `TestRemoveClientWithCredentialsRejectsExpiredSession` fail the same way. On the merged code those tests, the new `TestRemoveUserRejectsSessionBelongingToAnotherUser` and `TestRemoveUserReportsUnknownUser`, and the full suite pass. Concurrency is coordinated by the `passwordCompared` seam with buffered `compared` and closable `resume` channels across four simultaneous delete attempts; no fixed sleeps or timeouts. Race: `cd server && go test -race ./... -count=1` passed every package (including state in 17.9s, middleware in 11.2s, server in 11.9s). Caveats: password comparison remains off-lock, so safety depends on the locked re-checks of the password hash, email binding, and session identity/validity under the full event -> reservation -> client write lock; `removeClientLocked` is now the shared cleanup path for both `RemoveClient` and `RemoveClientWithCredentials`, preserving the reservation-ticket refactor. `passwordCompared` is a package-level test seam, so these tests must stay non-parallel. An unknown email maps to `ErrClientNotFound` while wrong password or session maps to `ErrAuthentication`.
