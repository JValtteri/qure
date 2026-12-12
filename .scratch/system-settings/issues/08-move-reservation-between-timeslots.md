# 08 Server: amend may move a reservation to another timeslot

Status: open
Blocked by: 06, 07

- `amendOwnReservationLocked`: if requested timeslot ≠ stored, perform cancel-in-old + register-in-new in the same transaction, same reservation ID; roll back on failure (closed slot, seat limit, unknown slot).
- Keep cross-event moves rejected; keep ownership errors indistinguishable.
- Update `ownReservationObjectLocked` docs; tests mirroring `reservation_ownership_test.go` and `reservation_concurrency_test.go`, incl. queue promotion in the old slot.
