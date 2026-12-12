# System settings, expiry cleanup, guest conversion, seat limit, reservation modify

Status: implemented

## Goal

1. A **System settings** tab in admin tools, visible to and usable by full administrators (`role == "admin"`) only.
2. Removal of expired entries: events, reservations and temporary (guest) users. Retention is editable in System settings.
3. A temporary account can be turned into a normal account from the user menu.
4. Events can be saved with timeslots that have zero seats.
5. The default increment between timeslots in the event editor is editable in System settings.
6. A cap on the total seats one user can have reserved at once, editable in System settings.
7. A user who already has seats in an event sees **Modify reservation** instead of **Reserve**. The form opens with their timeslot pre-selected and highlighted, and confirming modifies the reservation.

## Current state (what the code does today)

- `config.Config` is loaded once from `config.json` and is frozen. `config.go` says: "There is intentionally no runtime config reload."
- `RESERVATION_OVERTIME` (default 3600 s) is added to the **timeslot** start when a reservation is created and stored as `Reservation.Expiration` (`state/reservations.go`). Nothing ever reads it to remove anything.
- `TEMP_CLIENT_AGE` (30 days) sets `Client.ExpiresDt` for temporary clients. Normal clients get `ExpiresDt = max` (`calculateExpiration`). Nothing removes expired clients.
- Events have `DtStart`/`DtEnd` and no expiry.
- State is saved to the GOB file **only at shutdown** (`server.Server`). There is no periodic task.
- Admin endpoints check `adminAuthority` (`role == "admin"`), and staff endpoints check `staffAuthority`.
- The admin tools sub-tabs live in `client/src/components/UserForm/UserForm.tsx` (`adminMode` 1 = Reservations, 2 = All users, which is admin-only).
- Slot size: the server checks `minSlotSize = 1` (`middleware/validation_event.go`). The client checks `MIN_SLOT_SIZE = 1` (`api/inputLimits.ts`, `EventCreation.tsx`, `TimeslotEditor.tsx`).
- The timeslot increment is the hard-coded `NEW_SLOT_OFFSET_MINUTES = 20` in `TimeslotEditor.tsx`.
- Amending a reservation changes **only its size**. `ownReservationObjectLocked` rejects a different timeslot. `/api/user/amend` is routed to `ware.MakeReservation` with a reservation `Id`.
- `Authentication` (the session/login reply) carries `User`, `Authenticated` and `Role`, but not `IsTemporary` or `ExpiresDt`.
- A temporary client's password is its first reservation ID. `BookerPasswordDialog` lets the booker change it using the usual password change.

## Design

### Runtime system settings (the foundation)

A new state-owned `SystemSettings` record, separate from the frozen `Config`:

| Field | Meaning | Default (seeded from config.json on first boot) |
|---|---|---|
| `RetentionSeconds` | How long past its start an entry is kept (see Expiry) | `RESERVATION_OVERTIME` |
| `TimeslotIncrementMinutes` | Default gap between timeslots in the editor | 20 |
| `MaxSeatsPerUser` | Most seats one user can hold at once; 0 = unlimited | 0 |

- It lives in `state` behind its own `settingsMu` and is persisted as a new `Settings` field on `saveload.PersistedStore`. GOB tolerates the missing field in old files: those load with no settings, so the defaults are seeded.
- `config.json` stays the startup source of defaults. Once settings are stored in the DB, the stored values win. **This narrows the "no runtime reload" rule in `config.go`: deployment config stays frozen, while operational settings become runtime state.** Record this in an ADR (`docs/adr/0001-runtime-system-settings.md`) and update the comment in `config.go`.
- Endpoints:
  - `POST /api/admin/settings`: read the settings (`adminAuthority`).
  - `PUT /api/admin/settings`: update them (`adminAuthority`). The request is validated with the same `Validate(path)` pattern and has range caps: retention 0 to 365 days, increment 1 to 720 min, seat limit 0 to 10000.
  - `POST /api/settings`: the public subset (increment and seat limit), so the event editor and the reservation form can read them without admin rights.
- A successful update calls `state.Save` so the change survives a crash.

### Expiry cleanup

- A background janitor goroutine starts in `server.Server`. It runs once at startup and then every `CLEANUP_INTERVAL_MINUTES` (a new frozen config value, default 10), and stops on the shutdown context.
- One pass takes `lockAllStateWrite()` once and removes:
  - **Reservations** where `Timeslot + RetentionSeconds < now`. Expiry is computed from the current setting, not from the stored `Expiration`, so changing the setting applies to existing reservations. `Expiration` in the reply is computed the same way. Removal goes through `removeReservationsMatchingLocked`, so every index stays consistent.
  - **Events** where `max(DtEnd, last timeslot) + RetentionSeconds < now`. The rest of the removal is the same as `RemoveEvent`, but without its own locking.
  - **Temporary clients** where `ExpiresDt < now` and that hold no remaining reservations. Removal goes through `removeClientLocked`.
- After a pass that removed anything, the state is saved.
- Every pass writes one log line with the counts. It never logs emails.
- Normal and staff accounts are never removed by expiry.

### Guest → normal account

- `Authentication` gains `IsTemporary bool` and `ExpiresDt utils.Epoch`. The client stores them in `AuthState`.
- `Client` gains `PasswordChosen bool`: set by any password change or admin reset, false at temporary account creation. A temporary account has a *generated password* while `PasswordChosen` is false. Accounts from older DB files decode as false, which is the safe default.
- New endpoint `POST /api/user/convert` (session). With a generated password it also requires `NewPassword` (at least `MIN_PASSWORD_LENGTH`), and the conversion and the password change happen in one transaction. With a self-chosen password no password change is needed.
- State: `ConvertTemporaryClient` sets `IsTemporary = false` and `ExpiresDt = calculateExpiration(false)` (never expires, the same as registration), with session ownership re-checked under the client lock.
- UI: in the user menu (`UserForm`, between its header and the tabs, so on every tab), temporary users see the line "This is a temporary account. It expires on {date}." and a **Make permanent account** button. It asks for a new password only when the account still has its generated password, and otherwise asks for a simple confirmation.

### Zero-seat timeslots

- Lower `minSlotSize` and `MIN_SLOT_SIZE` to 0.
- A timeslot with 0 seats is **closed**. It is shown greyed out as "0 / 0", it cannot be selected in `TimeslotList`, and `MakeReservation` rejects it with a new `errcode.TimeslotClosed`. Without this rule it would silently queue every booking.
- An event whose timeslots are all at 0 can still be saved.

### Timeslot increment

`TimeslotEditor` reads `TimeslotIncrementMinutes` from the public settings, falling back to 20 while loading or on error, in place of `NEW_SLOT_OFFSET_MINUTES`.

### Seat limit per user

- It is checked inside the reservation transaction (`MakeReservation` and amend) under the existing locks. The check counts the sum of `Size` (confirmed plus queued) over the client's unexpired reservations, plus the change being requested. A request over the limit fails with `errcode.SeatLimit` and `ErrorParams{"max": N}`, and nothing is booked.
- **Admin actions are exempt**: `AdminAmendReservation` does not check it. Bookings that staff and admins make for themselves are checked like everyone else's.
- Anonymous bookings (a new temporary client) are checked too. Their count starts at 0.
- Lowering the limit does not touch existing reservations. It only blocks increases.

### Modify reservation

- `DetailCard` loads the user's reservations (`listReservations`) and filters them to this event. If there are any, the main button reads **Modify reservation**.
- `ReservationForm` gets a `mode: "new" | "modify"` and the existing reservations for the event:
  - The timeslot that holds a reservation is pre-selected and marked with a "Your reservation" highlight in `TimeslotList`. When the event has several reservations, each of their slots is highlighted and the first one is pre-selected.
  - The size field is pre-filled with that reservation's `Size`.
  - The confirm button reads **Confirm changes**.
- Server: `/api/user/amend` (and `amendOwnReservationLocked`) accepts a **different timeslot in the same event**. When the timeslot changes, the reservation moves in one locked transaction: it is cancelled in the old slot (advancing that queue) and registered again in the new slot under the same ID. If the new slot cannot hold even a queue entry (it is closed or over the seat limit), the whole move is rolled back. Moving to another event stays rejected.
- A user may hold reservations in several timeslots, so the form never moves seats between slots. Picking a slot that has no reservation of theirs starts a new booking there, within their seat allowance; picking one of their highlighted slots switches the form to editing that reservation. (The server still accepts a timeslot change on amend; the form no longer sends one.)
- While a reservation is being edited, the form shows a red **Cancel reservation** button. The button that closes the form reads **Close**.
- The size field's maximum is the seats left in the user's allowance: the limit less the seats held in their other reservations, in every event.

## Ticket order

See `issues/`. Tickets 01, 05, 06 and 07 can start right away. 02 and 04 follow 01, 03 follows 02, and 08 follows 04, 05 and 07.

## Testing notes

- Go: tests under `state`, `middleware` and `server` for each endpoint, each lock path and each validation cap. Run them with `-race` for the janitor and the move.
- Client: jest tests for every UI piece. Any test that renders an expiry date or a timeslot must follow the AGENTS.md timezone rule: compute the expected string with the same formatter, and run with `TZ=UTC` and `TZ=America/Los_Angeles`.

## Open decisions (defaults chosen above; confirm or change)

1. **Retention anchor.** The request says "past the start of the event", but the existing variable is measured from the **timeslot** start. The plan uses the timeslot start for reservations and the end of the event for events, so a multi-day event is not removed while it is still running.
2. **Default retention.** 1 h (`RESERVATION_OVERTIME`) removes an event one hour after it ends, which may be too short for admins to review it afterwards. Consider a longer default, such as 7 days.
3. **Zero-seat slots.** The plan treats them as closed. The alternative is that they stay bookable and every booking queues.
4. **Seat limit scope.** The plan counts queued seats, and exempts only admin-made changes, not staff.
5. **Guest conversion.** Decided: a new password is required only while the generated (reservation ID) password is still in use.
