# 06 Limit total seats per user

Status: open
Blocked by: 01

See spec § Seat limit per user.

- Helper `seatsHeldLocked(clientID, now)`; check in `MakeReservation` (new + amend, and the move in 08) before registering.
- `errcode.SeatLimit` with `ErrorParams.max`; client translation + `serverErrorText` mapping.
- Admin amend exempt. 0 = unlimited.
- Reservation form shows the limit hint when set.

Done when: tests for exact-limit, over-limit, amend down allowed, concurrent bookings by the same user can't exceed limit.
