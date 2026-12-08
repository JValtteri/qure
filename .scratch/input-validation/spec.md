# Input Validation (DoS-focused) Spec

## Goal

Add a simple, low-overhead input validation pass across all existing user-facing write-capable surfaces (auth/account, reservations, events, admin/config). Primary concern: protect the server from DoS on limited hardware (oversized/malformed/abusive requests) and obvious bad input that causes unnecessary work or state bloat. Secondary: report/significant non-DoS issues as deferred tracked issues.

## Scope

- **In scope:** data flowing from frontend to backend on write-capable endpoints; backend request decoding/validation; frontend input limits and field-error mapping for those flows.
- **Out of scope:** implementation in this planning step; semantic/business validation not justified by DoS/data-breach risk (tracked as deferred issues); legacy stored data cleanup/migration (legacy data tolerated on read/display).

## Decisions

- **Validation strategy:** central strict decode gate + request size limit as main protection. Add per-request validation only when necessary for DoS/data breaches and justified by perf/threat.
- **Decode gate:** keep existing `http.MaxBytesReader` + `REQUEST_SIZE_LIMIT` (default 30720 bytes). Decode JSON once with strict decoder behavior: disallow unknown fields and reject trailing tokens. Malformed/unknown/too-large/unreadable/invalid JSON body => HTTP `400` JSON `{"Error":"invalid request","Fields":{...}}`.
- **No-input endpoints:** endpoints that intentionally accept no body/empty payload may accept empty/no body (`/api/events`, `/api/session/auth`, `/api/user/logout`, `/api/user/list`, `/api/admin/users`). If a JSON body is present, strict decode still applies.
- **Error contract (validation failures):** `400` JSON with PascalCase shape `{"Error":"invalid request","Fields":{"FieldName":"reason"}}` (field keys match request field names).
- **Logging:** one stdlib log line per rejected bad request with `reason`, `method`, `path`, `remote_ip`, `user` (or `-` when not applicable). Best-effort user only from already-parsed request / already-known context; no extra lookup. Never log passwords, secrets, or full sensitive payloads.
- **Frontend behavior:** no new validation/UI library. On 400 field errors, map known fields to existing inputs and mark with existing `.wrong` red-border style; use existing popup/inline message fallback when no field mapping applies. Frontend enforces sane maxLength/min/max/required checks matching backend DoS caps.
- **Password min rule:** backend min password length remains config-driven (`MIN_PASSWORD_LENGTH`, default 8). Frontend must not enforce a stricter min than backend; frontend may enforce required/max 128.

## DoS-justified per-request caps (backend authoritative)

Apply only cheap checks (length/count/whitelist/range), before mutation and before expensive password hashing where applicable:

- `User` (email/username field): trimmed, required where used, max 254.
- `Password` / `NewPassword`: required where used, max 128 bytes/runes; do not trim; min remains backend config check.
- IDs (`EventID`, reservation `Id`, etc.): trimmed, required where used, max 64.
- `Role`: whitelist `user|staff|admin` for role changes.
- Reservation `Size`: integer `1..100`; cancel keeps existing `Size == 0` contract.
- Event `Name`: trimmed, required where used for create/edit, max 120.
- `ShortDescription`: trimmed, max 280.
- `LongDescription`: trimmed, max 5000.
- Timeslots per event: max 100 entries.
- Timeslot slot `Size`: integer `1..1000`.
- Existing `REQUEST_SIZE_LIMIT` remains 30720 bytes.

## Explicitly deferred (tracked separately)

- Backend semantic/business validation not justified by DoS-first pass: email format strictness beyond basic need, `DtEnd > DtStart`, timeslot existence for event, past-date rules, business max-party rules beyond hard cap.
- Inconsistent API error contract across existing endpoints (`200` + `Error` fields / empty objects / plain-text HTTP errors) except the new 400 validation contract introduced by this work.
- Any legacy stored-data cleanup.

## Notes

- No new dependencies/frameworks.
- Keep behavior compatible for valid requests.
- Frontend and backend work are split into separate tickets.
