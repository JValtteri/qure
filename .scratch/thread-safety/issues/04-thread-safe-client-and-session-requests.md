# 04: Route client and session requests through the locked state API

**What to build:** Concurrent register, login, logout and password change requests behave correctly. Client data handed to handlers is a copy, so a handler cannot change shared state by accident.

**Blocked by:** 03: Add state-owned locks and locked helpers beside the current API.

**Status:** ready-for-agent

- [ ] Two concurrent registrations with the same email produce one client and one session.
- [ ] Session resume and expiry culling never remove a live session.
- [ ] Password change removes old sessions and leaves one new valid session, even under concurrent requests.
- [ ] Client data returned to handlers is a copy.
- [ ] Client mutations use IDs instead of live pointers.
- [ ] HTTP concurrency tests for these paths pass under the race detector.
