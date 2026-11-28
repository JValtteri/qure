# 05: Route event requests through the locked state API

**What to build:** Concurrent event list, read, create, edit and delete requests are safe. Event replies are deep copies, so response encoding cannot read data that a reservation request is changing.

**Blocked by:** 03: Add state-owned locks and locked helpers beside the current API.

**Status:** ready-for-agent

- [ ] Event replies are deep copies and caller changes cannot alter stored events.
- [ ] Event create, edit and delete do not race with event reads.
- [ ] Event edits and reservation writes leave one consistent event state.
- [ ] Concurrent event list responses contain stable timeslot data during JSON encoding.
- [ ] HTTP concurrency tests for event paths pass under the race detector.
