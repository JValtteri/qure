# 04: Backend event and admin validation caps

**What to build:** Cheap, DoS-justified request validation for event create/edit/delete and admin event/user-management endpoints. Oversized or structurally abusive event/admin payloads are rejected before state mutation with structured 400 field errors, limiting text, timeslot count/size, IDs, and admin credentials/roles to safe bounds.

**Blocked by:** 01 - Backend strict decode gate.

**Status:** ready-for-agent

- [ ] Event `Name` is trimmed where safe, required for create/edit, and capped at 120 characters; `ShortDescription` capped at 280; `LongDescription` capped at 5000.
- [ ] Event payloads allow at most 100 timeslots; each timeslot `Size` is validated as integer `1..1000`.
- [ ] Event/admin IDs are trimmed where safe, required where used, and capped at 64 characters.
- [ ] Admin user-management payloads enforce `User` max 254, password max 128 (not trimmed), and `Role` whitelist `user|staff|admin` where applicable.
- [ ] Invalid event/admin payloads return 400 field errors and do not mutate event/user state.
