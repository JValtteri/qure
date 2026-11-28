# 06: Route reservation requests through the locked state API

**What to build:** Concurrent reserve, amend and cancel requests are safe. Capacity, queue and confirmed counts stay correct. Reservation replies carry only the small event fields that callers need.

**Blocked by:** 03: Add state-owned locks and locked helpers beside the current API; 05: Route event requests through the locked state API.

**Status:** ready-for-agent

- [ ] Concurrent reservations on the same timeslot keep capacity and queue correct.
- [ ] Create, amend and cancel on the same reservation produce one final state.
- [ ] Reservation IDs stay unique under concurrent creation.
- [ ] Queue promotion updates confirmed counts once and does not lose updates.
- [ ] Reservation replies use the small reservation view and do not copy timeslot maps.
- [ ] HTTP concurrency tests for reservation paths pass under the race detector.
