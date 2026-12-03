# 04: Fix the event editor timeslot flow end-to-end

**What to build:** An admin can create or edit an event, add and remove timeslot
rows, is blocked when a required time is empty, and saves a correct POSIX
timeslot payload.

**Blocked by:** 03.

**Status:** ready-for-agent

- [ ] Editable rows are owned by the event editor form; the row editor is controlled.
- [ ] The shared timeslot signal, two-way synchronization effects, and the
      initial-load flag are gone.
- [ ] Empty required rows are marked invalid and block the save call.
- [ ] The payload is correct after adding, removing, and editing rows and after
      changing the event date or start time.
- [ ] Tests cover edit-mode population and the save payload, not just a fresh form.
