# 08: Move a reservation to another timeslot

**What to build:** In the modify form, the user selects a different timeslot of the same event (one without their reservation) and confirms. The reservation moves there under the same reservation ID, optionally with a changed size, in one transaction: it leaves the old timeslot (whose queue advances) and is registered in the new one, confirmed or queued by the usual rules. If the target is closed or the result would exceed the seat limit, the whole move is refused and nothing changes. Moving to another event stays refused.

**Blocked by:** 04 (Seat limit per user), 05 (Zero-seat timeslots), 07 (Modify reservation from the event page)

**Status:** ready-for-agent

- [ ] Moving to a slot with room confirms the seats there and frees them in the old slot, promoting the old slot's queue
- [ ] Moving to a full slot queues the seats there
- [ ] Moving to a closed or unknown slot, or over the seat limit, is rejected and leaves both slots unchanged
- [ ] Another user's reservation ID gets the same not-found error as an unknown ID
- [ ] Race-detector test with concurrent moves and bookings on the same slots
- [ ] The modify form's confirmation reflects the new timeslot
