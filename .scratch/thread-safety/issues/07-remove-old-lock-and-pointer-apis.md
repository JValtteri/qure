# 07: Remove old locks and pointer-based state APIs

**What to build:** `state` becomes the only lock owner. `model` holds data only. No caller can bypass the boundary or mutate shared data through a stale pointer.

**Blocked by:** 04: Route client and session requests through the locked state API; 06: Route reservation requests through the locked state API.

**Status:** resolved

- [x] Only `state` owns locks.
- [x] `model` has no package-level locks and no raw lock methods.
- [x] No exported `state` function returns a live client, reservation or event.
- [x] State mutators take IDs instead of pointers.
- [x] Old helper names are removed once no caller remains.
- [x] The full test suite passes after the old API is gone.

## Comments

- Merged `ts/07-remove-old-lock-and-pointer-apis` (implementer commit `e8baa72`) into `thread-safety-integration` as a fast-forward with no conflicts, preserving the earlier ticket merges. Verified from `server` with `go test ./... -count=1` and `go test -race ./... -skip TestMultipleSaves -count=1`; all packages passed. The pre-existing `TestMultipleSaves` race remains for ticket 08.
