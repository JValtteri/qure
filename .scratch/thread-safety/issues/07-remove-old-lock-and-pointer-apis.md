# 07: Remove old locks and pointer-based state APIs

**What to build:** `state` becomes the only lock owner. `model` holds data only. No caller can bypass the boundary or mutate shared data through a stale pointer.

**Blocked by:** 04: Route client and session requests through the locked state API; 06: Route reservation requests through the locked state API.

**Status:** ready-for-agent

- [ ] Only `state` owns locks.
- [ ] `model` has no package-level locks and no raw lock methods.
- [ ] No exported `state` function returns a live client, reservation or event.
- [ ] State mutators take IDs instead of pointers.
- [ ] Old helper names are removed once no caller remains.
- [ ] The full test suite passes after the old API is gone.
