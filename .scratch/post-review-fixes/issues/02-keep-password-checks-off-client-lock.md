# 02: Keep password checks off the client lock

**What to build:** A busy login stream no longer stalls unrelated client and session work. A login that started with an old password still cannot create a usable session after that password has been rotated, and the regression test genuinely detects that interleaving rather than merely observing lock timing.

**Blocked by:** None (can start immediately).

**Status:** resolved
Type: task

- [x] Password hashing for login and enhanced password checks happens without holding the lock that guards client state.
- [x] A password change that completes while a login is in flight leaves no session usable with the old password.
- [x] The login/password-rotation regression test fails against a split check-then-insert implementation and passes against the fixed one.
- [x] The test coordinates the interleaving with channels rather than fixed sleeps or timeouts.
- [x] Full backend suite passes with the race detector.

## Answer

Login and enhanced password checks copy the stored hash under a short lock, compare it off-lock, then re-check the live hash under a client lock before adding a session; channel-coordinated tests prove a password rotation during the comparison leaves no usable old session.

## Comments

- Merged `prf/02-keep-password-checks-off-client-lock` (implementer commit `524ef7a`) into `post-review-fixes-integration` as merge commit `89a8e7e`; ort combined both changed files with no conflicts. Red/green: in an isolated copy with the live-hash re-check removed from `VerifyPasswordAndAddSession`, `TestPasswordLoginCannotCreateSessionAfterRotation` failed with `login that finished after rotation: got <nil>, want authentication failed`; on the merged code it passes, as does `TestVerifyPasswordDoesNotBlockClientWrites`. The interleaving is coordinated through channels (`compared`/`release` and the `passwordCompared` seam), with no fixed sleeps or timeouts. Race: `cd server && go test -race ./... -count=1` passed every package (including state in 16.6s and server in 12.2s). Caveats: comparisons now run off-lock, so a rotation finishing mid-login rejects that login with `ErrAuthentication` by design; `passwordCompared` is a package-level test seam, so these tests must stay non-parallel.
