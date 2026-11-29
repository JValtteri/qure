# Map: Post-review fixes

## Notes

This effort cleans up review findings on the four resolved thread-safety
tickets. No ticket changes status; check-boxes and comments stay intact. The
thread-safety spec remains the source of truth for lock and test rules.

## Decisions-so-far

- 01 — The reservation-timeslot ticket belongs in its own feature directory; the move was content-preserving and left no duplicate. [01: Move reservation ticket](issues/01-move-reservation-ticket.md)
- 02 — Password comparison happens off-lock and is followed by a live-hash re-check before a session is inserted; tests coordinate the interleaving with channels. [02: Keep password checks off the client lock](issues/02-keep-password-checks-off-client-lock.md)
- 03 — Account deletion authorizes against one live client using a state-owned credentials bundle, with session, password and email re-checked under the full lock before cleanup. [03: Delete an account only with a live session and password](issues/03-delete-account-with-live-credentials.md)
- 04 — Enhanced admin authority re-checks hash, session, fingerprint and role in one write lock, checks fingerprints regardless of strict-session config, and returns one live identity for success and failure; `[Unknown]` is only for sessions that identify no client. [04: Authorize enhanced admin actions against one live client](issues/04-live-enhanced-admin-authority.md)

## Fog

- Runtime config reload must stay out of scope; test setup may write the
  startup config value directly before any goroutine starts.
- The no-op `passwordCompared` seam is retained only because the off-lock
  comparison point has no other channel-only test seam.
