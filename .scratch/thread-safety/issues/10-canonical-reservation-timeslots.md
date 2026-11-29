# 10: Keep reservation timeslots canonical across event edits and reload

**What to build:** Reservation timeslot state has one canonical source. Editing an event or reloading from disk must not leave bookings stranded in detached event copies, and later amend/cancel operations must not drop or resurrect other reservations on the same timeslot.

**Blocked by:** None.

**Status:** ready-for-agent

- [ ] Stored reservations no longer hold event copies that can diverge from the canonical `events[id]` value.
- [ ] Register, amend and cancel compute capacity from and write back to the same canonical timeslot map.
- [ ] After an admin event edit followed by amend/cancel of an existing reservation, every reservation in `reservations.ByID` is still represented correctly in the event timeslot (no booking disappears while its record remains).
- [ ] After a save/reload, amending or cancelling a loaded reservation does not resurrect a different reservation ID in the canonical timeslot.
- [ ] A regression test covers edit-then-amend/cancel and reload-then-cancel; `go test -race ./... -count=1` passes from `server/`.

## Comments

Found during review of the implementation after `1eddbfe` (HEAD `6c394ca`). `state.newReservationObjectLocked` shallow-copies `events[id]` and stores `&event` on every reservation (`server/internal/state/reservations.go:182-203`). `EditEvent` replaces the whole event value (`server/internal/state/events.go:47-55`), and gob reload creates separate event copies per decoded reservation (`server/internal/state/precistance_api.go:66-77`), while the locked helpers read the timeslot from `oldReservation.Event` and write it through `r.Event` (`server/internal/state/model/reservation_model.go:48-53,74-77,149,159`).

Reproduction before a fix: capacity 2, reserve A → A holds `[A]`; admin edits the event → canonical map becomes `E2`, A still points to old map `E1`; reserve B → B is added to `[A,B]` in `E2`; amend A → capacity is computed from stale `[A]` and `[A,A]` is written to `E2`, dropping B even though B remains in `reservations.ByID`. A similar detached-copy effect after reload can make a cancel resurrect another saved reservation ID.

This bug predates `1eddbfe` (the old code also obtained a copied event via `GetEvent`), so it is newly tracked here as a reliability bug rather than a regression introduced by the thread-safety work. The full backend suite passes with `go test -race -count=1 ./...`; the race detector does not catch this logic bug.

Suggested fix: store only `EventID` on reservations and have the locked helpers read and write the canonical `events[id].Timeslots`, or repoint all stored reservations to the canonical event (sharing its timeslot map) under the write locks after `EditEvent` and `Load`. Ensure the same timeslot map is used for both the capacity calculation and the write-back.
