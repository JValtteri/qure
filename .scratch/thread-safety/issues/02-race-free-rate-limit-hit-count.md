# 02: Make rate-limit hit count race-free

**What to build:** The watchdog can read blocked-request counts while requests call `Allow`. The abuse log keeps the offending IP and the correct count.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] The watchdog and `Allow` no longer race on the blocked-request count.
- [ ] The blocked-request count matches concurrent blocked traffic.
- [ ] The reset log keeps the offending IP and the hit count.
- [ ] Rate limits still block, refill and reset as configured.
- [ ] Existing limiter tests pass under the race detector.
