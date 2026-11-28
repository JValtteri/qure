# 03: Add state-owned locks and locked helpers beside the current API

**What to build:** Developers get a safe locked path in `state` while current callers keep working. The new locks, locked helpers and copy types exist before any call site moves. There is no user-visible behaviour change yet.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] `state` owns private locks for the client, event and reservation collections.
- [ ] Exported `state` functions around the new API take the needed locks.
- [ ] Unexported helpers that require a held lock use a `...Locked` name and are called only from `state`.
- [ ] `Client.Clone`, `Event.Clone` and `ReservationView` exist and copy only mutable parts needed by callers.
- [ ] All current callers still work and all existing tests pass.
- [ ] No other package can see or take the new locks.
