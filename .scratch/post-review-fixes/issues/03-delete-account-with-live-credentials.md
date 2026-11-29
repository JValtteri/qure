# 03: Delete an account only with a live session and password

**What to build:** A user-deletion request is authorized against the same live client that is deleted. A concurrent logout, session rotation or password change cannot leave an account deleted on the strength of a credential that was already invalid when deletion happened.

**Blocked by:** 02: Keep password checks off the client lock.

**Status:** ready-for-agent

- [ ] Session validity, password verification and account deletion are decided against one consistent view of the client.
- [ ] If the session is revoked or expires after the request starts, the account is not deleted.
- [ ] If the password changes after the request starts, the account is not deleted on the old password.
- [ ] Tests cover both stale-session and stale-password deletion attempts under concurrent load.
- [ ] Full backend suite passes with the race detector.
