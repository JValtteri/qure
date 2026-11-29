# 04: Authorize enhanced admin actions against one live client

**What to build:** An enhanced admin action is authorized only while the supplied session is still usable and the supplied password and role are still current. GDPR access records name the same user on both successful and failed attempts, and checking credentials does not leave an unused session behind.

**Blocked by:** 02: Keep password checks off the client lock; 03: Delete an account only with a live session and password.

**Status:** ready-for-agent

- [ ] Session validity, expiry, fingerprint, password and role are all checked on the same live client in one transaction.
- [ ] A session revoked after the request starts cannot authorize the action, even when the password is correct.
- [ ] A password or role change after the request starts cannot authorize the action with the old value.
- [ ] GDPR log lines report the same client identity whether the request succeeds or fails.
- [ ] No session is created as a side effect of an enhanced admin password check.
- [ ] Full backend suite passes with the race detector.
