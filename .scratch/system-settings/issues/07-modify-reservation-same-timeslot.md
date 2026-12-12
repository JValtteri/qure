# 07: Modify reservation from the event page (same timeslot)

**What to build:** A user who already holds seats in an event sees **Modify reservation** instead of **Reserve** on the event page. The reservation form opens with their timeslot pre-selected and marked with a "your reservation" highlight (distinct from the selection style), the size pre-filled, and the confirm button reading **Confirm changes**. Confirming changes the party size of that reservation using the existing amend. Success and partial popups are worded as a modification. If the user has several reservations in the event, each of their timeslots is highlighted, the first is pre-selected, and selecting another highlighted slot switches the form to that reservation.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Button label switches correctly on load, after booking, after cancelling, and on login/logout
- [ ] Pre-selection, highlight and pre-filled size are correct, including the multi-reservation case
- [ ] Confirming sends an amend of the existing reservation, never a new booking
- [ ] Users without a reservation in the event get the unchanged Reserve flow
- [ ] Translations for en/fi/sv; client tests pass under `TZ=UTC` and `TZ=America/Los_Angeles`
