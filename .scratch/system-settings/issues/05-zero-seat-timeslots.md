# 05: Zero-seat timeslots

**What to build:** An admin can save an event with timeslots set to 0 seats. Such a timeslot is closed: it shows as 0/0, cannot be selected in the reservation form, and the server refuses bookings on it with a dedicated error code.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Server and client validation accept 0 seats per timeslot
- [ ] Free-count displays and colour classes handle 0 totals without errors
- [ ] Closed timeslots are visibly disabled and not selectable
- [ ] A booking request on a closed timeslot is rejected with a translated message
- [ ] Editing a timeslot that holds reservations down to 0 keeps existing reservations and admits no new ones (covered by a test)
