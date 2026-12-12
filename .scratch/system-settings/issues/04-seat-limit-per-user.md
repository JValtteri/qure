# 04: Seat limit per user

**What to build:** The admin sets in System settings the most seats one user may hold at once across all their unexpired reservations (confirmed plus queued); 0 means unlimited. A new booking or size increase that would exceed it fails with a translated message naming the limit, and nothing is booked. Admin changes made on someone else's reservation are exempt. Lowering the limit never touches existing reservations; it only blocks increases. The reservation form shows the limit when one is set.

**Blocked by:** 01 (System settings tab with configurable timeslot increment)

**Status:** ready-for-agent

- [ ] Limit editable in System settings and readable from the public settings
- [ ] Checked inside the reservation transaction, for logged-in and anonymous bookings and for amends
- [ ] Booking exactly up to the limit succeeds; one seat over fails with a dedicated error code and the limit as a parameter
- [ ] Reducing a reservation's size is always allowed
- [ ] Concurrent bookings by the same user cannot together exceed the limit
- [ ] Admin amend bypasses the limit
- [ ] Translations for en/fi/sv
