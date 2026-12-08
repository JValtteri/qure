# 02: Backend auth and account validation caps

**What to build:** Cheap, DoS-justified request validation for auth/account/admin-user write endpoints (register, login, password change, delete account, admin role/password-protected user actions). Requests with missing/overlong identity or password fields are rejected before expensive work or state mutation, using the structured 400 validation response and bad-request logging from the decode gate.

**Blocked by:** 01 - Backend strict decode gate.

**Status:** ready-for-agent

- [ ] `User` is trimmed where safe, required where used, and capped at 254 characters.
- [ ] `Password` and `NewPassword` are required where used and capped at 128 characters/bytes (not trimmed); backend min password length remains config-driven (`MIN_PASSWORD_LENGTH`).
- [ ] Overlong passwords are rejected before Argon2 hashing/verification work on affected endpoints.
- [ ] `Role` changes accept only `user`, `staff`, or `admin`.
- [ ] Invalid auth/account/admin-user payloads return 400 field errors and do not mutate state or create sessions/users/role changes.
