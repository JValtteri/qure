# 02: Non-staff cannot book draft events (F-04)

**What to build:** A draft event is hidden from listings, but today anyone, including an anonymous visitor, can still book it if they know or guess its event ID. After this ticket, a new reservation on a draft event is rejected unless the caller's session belongs to staff or an admin. Anonymous visitors, temporary accounts and ordinary users get the same "event not found" style error as for an event that doesn't exist, so drafts are not revealed. Staff and admins can still book drafts, for example to test an event before publishing it.

Event ID generation is **not** changed in this ticket.

**Blocked by:** 01 (both change the reservation creation code; kept sequential for a linear history).

**Status:** ready-for-agent

- [ ] An anonymous reservation on a draft event fails, and no temporary account is left behind.
- [ ] A logged-in user's reservation on a draft event fails, with the same error as for a missing event.
- [ ] Staff and admin can reserve on a draft event.
- [ ] Reservations on published events work as before for every role.
- [ ] Amending or cancelling an existing reservation on an event that is now a draft still works for its owner. (Only *new* reservations are blocked.)
- [ ] Regression tests cover each role against draft and published events.
