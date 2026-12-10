# 08: Frontend event and admin input limits

**What to build:** Event create/edit and admin management UI flows apply sane client-side limits and show backend validation failures using the existing `.wrong` red-border style. Oversized event text, too many timeslots, invalid slot sizes, and invalid admin/user-management inputs are blocked or clearly marked using existing UI patterns.

**Blocked by:** 05 - Frontend API validation error plumbing.

**Status:** resolved

- [x] Event inputs enforce matching client-side caps/checks (name max 120, short description max 280, long description max 5000, max 100 timeslots, slot size 1..1000, required fields/IDs where applicable).
- [x] Admin user/role management inputs enforce matching caps/checks (user max 254, password max 128, role limited to allowed values where selected).
- [x] Backend 400 field errors map to corresponding event/admin inputs with existing `.wrong` styling.
- [x] When a field cannot be mapped, the UI falls back to existing popup/message behavior.
- [x] No new validation/UI library is added.

## Comments

Resolved on `input-validation-integration` (review fixes through bf0b4e2).
