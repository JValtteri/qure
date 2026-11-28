# 08: Save one consistent GOB file while requests run

**What to build:** An operator can trigger save while requests run and get one consistent GOB file. A second concurrent save does nothing. A crash or failed encode does not destroy the previous DB file.

**Blocked by:** 07: Remove old locks and pointer-based state APIs.

**Status:** ready-for-agent

- [ ] Save encodes all collections into a memory buffer while the locks are held.
- [ ] No live state is read after the locks are released.
- [ ] The buffer is written to a temporary file and renamed over the GOB file.
- [ ] A second concurrent save returns at once and writes nothing.
- [ ] Save keeps the current call shape with no result value.
- [ ] State saved during concurrent HTTP traffic reloads into one consistent set.
- [ ] `saveload` remains replaceable without changing state callers.
