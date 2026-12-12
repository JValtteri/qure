# 03 Remove expired events, reservations and temporary users

Status: open
Blocked by: 01

See spec § Expiry cleanup.

- `state.CleanupExpired(now)` under `lockAllStateWrite`; returns counts. Uses lock-free helpers (`removeReservationsMatchingLocked`, `removeClientLocked`, event removal without its own lock).
- Reservation expiry computed from `Timeslot + RetentionSeconds`; also use it for `Expiration` in `NewReservationView` (stop relying on stored value).
- Janitor goroutine in `server.Server` with ticker + ctx; save after a non-empty pass.

Done when: table tests for each entity incl. boundary (exactly at expiry), temp client with live reservation kept, queue promotion not triggered for removed slots incorrectly, `-race` concurrency test with reservations in flight.
