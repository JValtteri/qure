# 10: Deferred inconsistent API error contract

**What to build:** Not in scope for the DoS-focused validation pass. Track the broader API error-contract inconsistency so clients can handle failures uniformly after the new validation 400 contract lands.

**Blocked by:** None.

**Status:** reported

Type: improvement

- [ ] Audit endpoints that return `200` JSON with `Error` fields, empty objects/lists on auth failures, and plain-text HTTP errors.
- [ ] Define a consistent error contract for non-validation failures (auth, authorization, not found, conflicts, server errors) with backward-compatibility considerations.
- [ ] Align frontend API handling once a unified contract is chosen.

## Comments

Reported during grilling for input validation. Ticket 01 introduces a structured 400 contract for invalid requests, but existing success/failure response shapes remain mixed across the API.
