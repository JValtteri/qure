# 07 Allow timeslots with zero seats

Status: open
Blocked by: none

- `minSlotSize = 0` (server), `MIN_SLOT_SIZE = 0` (client); EventCreation validation and editor `min`.
- Closed-slot rule: `TimeslotList` disables cards with Size 0; `MakeReservation`/move reject with `errcode.TimeslotClosed`.
- Check free-count display and `countSlots` with 0 totals (no NaN / divide-by-zero in `freeCountClass`).
- Verify `EditEvent` behaviour when a slot holding reservations is set to 0 (existing reservations kept; nothing new admitted) and add a test.
