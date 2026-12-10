# 07: Frontend reservation input limits

**What to build:** Reservation creation and reservation edit/cancel UI flows apply sane client-side limits and show backend validation failures using the existing `.wrong` red-border style. Obvious bad reservation input is blocked or clearly marked before/after submission while keeping the current minimal UI patterns.

**Blocked by:** 05 - Frontend API validation error plumbing.

**Status:** resolved

- [x] Reservation inputs enforce matching client-side caps/checks (user/email max 254 where applicable, reservation size 1..100 for reserve/amend, required IDs/fields where available).
- [x] Backend 400 field errors map to corresponding reservation inputs with existing `.wrong` styling.
- [x] When a field cannot be mapped, the UI falls back to existing popup/message behavior.
- [x] Existing valid reservation create/amend/cancel flows continue to work.
- [x] No new validation/UI library is added.

## Comments

Resolved on `input-validation-integration` (review fixes through bf0b4e2).
