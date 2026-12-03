# 08: Clear remaining lint debt and contract old state writes

**What to build:** The client passes lint with zero errors and zero warnings,
with no stale direct signal-prop mutations or suppressions left behind.

**Blocked by:** 02, 03, 04, 05, 06, 07.

**Status:** ready-for-agent

- [ ] `npm run lint` reports zero problems.
- [ ] Suppressions that are no longer needed are removed.
- [ ] Remaining mechanical findings are fixed without behavior changes.
- [ ] `npm test -- --runInBand` and `npm run build` pass.
- [ ] A local commit is made.
