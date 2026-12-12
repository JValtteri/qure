# 05 Configurable timeslot increment

Status: open
Blocked by: 01

- Replace `NEW_SLOT_OFFSET_MINUTES` in `TimeslotEditor.tsx` with a prop/hook value from public settings (fallback 20).
- Update `test.event-editor-timeslots.tsx` / `test.eventCreation-timeslots.tsx`; compute expected times, don't hardcode local clock times derived from epochs.
