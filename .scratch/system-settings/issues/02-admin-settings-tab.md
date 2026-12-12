# 02 Admin tools: System settings tab

Status: open
Blocked by: 01

- `UserForm.tsx`: third admin sub-tab (`adminMode` 3) "System settings", `hidden` unless `role === "admin"` (render nothing for staff, not just hidden).
- New `components/SystemSettings/SystemSettings.tsx` (lazy-loaded): fields for retention (entered in hours/days), timeslot increment (min), max seats per user (0 = unlimited); Apply button; field errors via `handleRequestError`.
- `api.ts`: `fetchAdminSettings`, `updateAdminSettings`, `fetchPublicSettings`; limits in `inputLimits.ts`.
- Translations en/fi/sv.

Done when: jest tests cover admin sees tab, staff doesn't, save round-trip, validation highlight.
