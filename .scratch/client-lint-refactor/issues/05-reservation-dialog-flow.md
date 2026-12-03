# 05: Fix the reservation dialog flow end-to-end

**What to build:** A user can select a slot, enter or confirm an email and party
size, accept the policy, submit a reservation, see the result, and close the
dialog; refreshed slot counts appear without a browser reload.

**Blocked by:** 01, 03.

**Status:** ready-for-agent

- [ ] Dialog closing and refresh requests use named actions.
- [ ] The email draft resets on an auth identity change through a keyed field.
- [ ] Party size, policy consent, and confirmation state survive an auth change.
- [ ] Reservation size drafts reset only when the displayed reservation
      identity or open/closed state changes.
- [ ] Tests cover submit, close, auth-driven email reset, and slot refresh.
