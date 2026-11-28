# 04: Route client and session requests through the locked state API

**What to build:** Concurrent register, login, logout and password change requests behave correctly. Client data handed to handlers is a copy, so a handler cannot change shared state by accident.

**Blocked by:** 03: Add state-owned locks and locked helpers beside the current API.

**Status:** resolved

- [x] Two concurrent registrations with the same email produce one client and one session.
- [x] Session resume and expiry culling never remove a live session.
- [x] Password change removes old sessions and leaves one new valid session, even under concurrent requests.
- [x] Client data returned to handlers is a copy.
- [x] Client mutations use IDs instead of live pointers.
- [x] HTTP concurrency tests for these paths pass under the race detector.

## Comments

- Merged `ts/04-thread-safe-client-and-session-requests` (implementer commits `310b89e`, `79cbf08`, `5221b17`) into `thread-safety-integration` as a fast-forward with no conflicts, preserving the earlier ticket merges. Verified from `server` with `go test ./internal/state/... ./internal/middleware/... ./internal/server/... -count=1` and `go test -race ./internal/state/... ./internal/middleware/... ./internal/server/... -skip TestMultipleSaves -count=1`; all packages passed. The pre-existing `TestMultipleSaves` race remains for ticket 08.
