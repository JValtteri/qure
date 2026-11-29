# 02: Keep password checks off the client lock

**What to build:** A busy login stream no longer stalls unrelated client and session work. A login that started with an old password still cannot create a usable session after that password has been rotated, and the regression test genuinely detects that interleaving rather than merely observing lock timing.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] Password hashing for login and enhanced password checks happens without holding the lock that guards client state.
- [ ] A password change that completes while a login is in flight leaves no session usable with the old password.
- [ ] The login/password-rotation regression test fails against a split check-then-insert implementation and passes against the fixed one.
- [ ] The test coordinates the interleaving with channels rather than fixed sleeps or timeouts.
- [ ] Full backend suite passes with the race detector.
