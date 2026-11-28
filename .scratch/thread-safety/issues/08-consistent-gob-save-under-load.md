# 08: Save one consistent GOB file while requests run

**What to build:** An operator can trigger save while requests run and get one consistent GOB file. A second concurrent save does nothing. A crash or failed encode does not destroy the previous DB file.

**Blocked by:** 07: Remove old locks and pointer-based state APIs.

**Status:** resolved

- [x] Save encodes all collections into a memory buffer while the locks are held.
- [x] No live state is read after the locks are released.
- [x] The buffer is written to a temporary file and renamed over the GOB file.
- [x] A second concurrent save returns at once and writes nothing.
- [x] Save keeps the current call shape with no result value.
- [x] State saved during concurrent HTTP traffic reloads into one consistent set.
- [x] `saveload` remains replaceable without changing state callers.

## Comments

Resolved via merge of `ts/08-consistent-gob-save-under-load`. Fast-forward merge (no conflicts). Save now encodes a snapshot into a buffer under all state locks, releases them, then writes via temp file + atomic rename; duplicate saves are no-ops via `sync.Mutex.TryLock`, and `WaitForSave` replaces the old WaitGroup handshake at shutdown. `saveload` exposes `EncodeGob`/`WriteGobFile` behind replaceable seams in state. Both `go test ./... -count=1` and `go test -race ./... -count=1` pass from `server/`.
