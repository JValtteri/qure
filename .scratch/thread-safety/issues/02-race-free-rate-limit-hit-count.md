# 02: Make rate-limit hit count race-free

**What to build:** The watchdog can read blocked-request counts while requests call `Allow`. The abuse log keeps the offending IP and the correct count.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] The watchdog and `Allow` no longer race on the blocked-request count.
- [x] The blocked-request count matches concurrent blocked traffic.
- [x] The reset log keeps the offending IP and the hit count.
- [x] Rate limits still block, refill and reset as configured.
- [x] Existing limiter tests pass under the race detector.

## Comments

- Merged `ts/02-race-free-rate-limit-hit-count` (implementer commit `8134a16`) into `thread-safety-integration` as `cfb0777`; no conflicts. Blocked hits use `atomic.Uint64`, and the watchdog logs the offending IP with the loaded count. Verified with `go test ./internal/server/ratelimiter/... -count=1` and `go test -race ./internal/server/ratelimiter/... -count=5`. One intermediate `-race` run hit a timing flake in the pre-existing `TestWatchdog` (unrelated to the atomic count); subsequent runs passed.
