# 01: Freeze startup config and use its hash settings

**What to build:** After the server starts, settings stay fixed. New passwords are hashed with the settings from loaded config. Passwords saved before this change still verify.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] Config values cannot change after startup load.
- [x] New hashes use the loaded hash settings instead of compile-time defaults.
- [x] Saved hashes created with older settings still verify.
- [x] Existing config, crypt and server tests pass.

## Comments

- Merged `ts/01-freeze-config-and-use-hash-settings` (implementer commit `39d3abb`) into `thread-safety-integration` as `07eb69d`; ort resolved overlapping state files automatically with no conflicts, preserving the ticket 02 and 03 merges. Verified with `go test ./internal/config/... ./internal/crypt/... ./internal/server/... -count=1` from `server`; all packages passed. A known pre-existing state save/reset race remains for later tickets.
