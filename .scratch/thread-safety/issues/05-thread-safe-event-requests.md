# 05: Route event requests through the locked state API

**What to build:** Concurrent event list, read, create, edit and delete requests are safe. Event replies are deep copies, so response encoding cannot read data that a reservation request is changing.

**Blocked by:** 03: Add state-owned locks and locked helpers beside the current API.

**Status:** resolved

- [x] Event replies are deep copies and caller changes cannot alter stored events.
- [x] Event create, edit and delete do not race with event reads.
- [x] Event edits and reservation writes leave one consistent event state.
- [x] Concurrent event list responses contain stable timeslot data during JSON encoding.
- [x] HTTP concurrency tests for event paths pass under the race detector.

## Comments

- Merged `ts/05-thread-safe-event-requests` (implementer commit `70b183d`) into `thread-safety-integration` as a fast-forward with no conflicts, preserving the earlier ticket merges. Verified from `server` with `go test ./internal/state/... ./internal/middleware/... ./internal/server/... -count=1` and `go test -race ./internal/state/... ./internal/middleware/... ./internal/server/... -skip TestMultipleSaves -count=1`; all packages passed. The pre-existing `TestMultipleSaves` race remains for ticket 08.
