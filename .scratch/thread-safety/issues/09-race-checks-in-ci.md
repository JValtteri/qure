# 09: Enforce race checks in CI

**What to build:** Race faults fail pull requests through a dedicated CI job. The normal fast coverage job stays fast.

**Blocked by:** 02: Make rate-limit hit count race-free; 08: Save one consistent GOB file while requests run.

**Status:** ready-for-agent

- [ ] A separate CI job runs the full backend suite with the race detector.
- [ ] The existing fast coverage job is unchanged.
- [ ] The race job is required for pull requests.
- [ ] Known limiter, state and handler tests pass under the race detector.
