# 03: Backend reservation validation caps

**What to build:** Cheap, DoS-justified request validation for reservation create/amend/cancel endpoints. Invalid reservation payloads are rejected before state mutation with structured 400 field errors, covering required IDs/user values and hard size/count bounds that prevent abusive or bloating input.

**Blocked by:** 01 - Backend strict decode gate.

**Status:** ready-for-agent

- [ ] Reservation `EventId` and reservation `Id` are trimmed where safe, required where used, and capped at 64 characters.
- [ ] Reservation `User` is trimmed where safe, required where used, and capped at 254 characters.
- [ ] Reservation `Size` is validated as integer `1..100`; cancel keeps the existing `Size == 0` contract.
- [ ] Missing/overlong/invalid reservation fields return 400 field errors and do not mutate reservation state.
- [ ] Existing valid reserve/amend/cancel flows continue to work.
