# 03: Add state-owned locks and locked helpers beside the current API

**What to build:** Developers get a safe locked path in `state` while current callers keep working. The new locks, locked helpers and copy types exist before any call site moves. There is no user-visible behaviour change yet.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] `state` owns private locks for the client, event and reservation collections.
- [x] Exported `state` functions around the new API take the needed locks.
- [x] Unexported helpers that require a held lock use a `...Locked` name and are called only from `state`.
- [x] `Client.Clone`, `Event.Clone` and `ReservationView` exist and copy only mutable parts needed by callers.
- [x] All current callers still work and all existing tests pass.
- [x] No other package can see or take the new locks.

## Comments

- Merged `ts/03-state-owned-lock-scaffold` (implementer commit `773a357`) into `thread-safety-integration`; fast-forward, no conflicts. Added `state/locks.go`, locked exported helpers, `Client.Clone`/`Event.Clone`/`ReservationView` and tests. Verified with `go test ./internal/state/... ./internal/state/model/... ./internal/saveload/... ./internal/middleware/... -count=1` from `server`; all packages passed.
