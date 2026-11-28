# 06: Route reservation requests through the locked state API

**What to build:** Concurrent reserve, amend and cancel requests are safe. Capacity, queue and confirmed counts stay correct. Reservation replies carry only the small event fields that callers need.

**Blocked by:** 03: Add state-owned locks and locked helpers beside the current API; 05: Route event requests through the locked state API.

**Status:** resolved

- [x] Concurrent reservations on the same timeslot keep capacity and queue correct.
- [x] Create, amend and cancel on the same reservation produce one final state.
- [x] Reservation IDs stay unique under concurrent creation.
- [x] Queue promotion updates confirmed counts once and does not lose updates.
- [x] Reservation replies use the small reservation view and do not copy timeslot maps.
- [x] HTTP concurrency tests for reservation paths pass under the race detector.

## Comments

- Merged `ts/06-thread-safe-reservation-requests` (implementer commit `9b040d9`, merge `2db887a`) into `thread-safety-integration` as a fast-forward with no conflicts, preserving the earlier ticket merges. Verified from `server` with `go test ./internal/state/... ./internal/middleware/... ./internal/server/... -count=1` and `go test -race ./internal/state/... ./internal/middleware/... ./internal/server/... -skip TestMultipleSaves -count=1`; all packages passed on the final runs. The first normal run hit a pre-existing timing-sensitive `TestRefillTokens` failure in `internal/server/ratelimiter` (~11 tokens after a 5ms sleep against a >10 tolerance), which passed on rerun and is unrelated to this ticket. The pre-existing `TestMultipleSaves` race remains for ticket 08.
