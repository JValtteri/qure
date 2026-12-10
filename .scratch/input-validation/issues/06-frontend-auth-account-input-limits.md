# 06: Frontend auth and account input limits

**What to build:** Auth/account/admin-password UI flows (login/register, password change, account delete, admin password-confirmed user actions) apply sane client-side limits and show backend validation failures using the existing `.wrong` red-border style. The frontend blocks obviously oversized/empty required input where appropriate but does not enforce a stricter password minimum than the backend config-driven rule.

**Blocked by:** 05 - Frontend API validation error plumbing.

**Status:** resolved

- [x] Login/register/password-change/delete/admin-password inputs enforce matching client-side caps (including password max 128 and user/email max 254 where applicable) and required checks where appropriate.
- [x] Frontend does not enforce a stricter password minimum than backend; too-short passwords surface as backend validation errors.
- [x] Backend 400 field errors map to the corresponding auth/account inputs with existing `.wrong` styling.
- [x] When a field cannot be mapped, the UI falls back to existing inline/popup error messaging.
- [x] No new validation/UI library is added.

## Comments

Resolved on `input-validation-integration` (review fixes through bf0b4e2).
