# 07: Cheap fingerprint hashing, cap on concurrent Argon2, sessions per client (F-10)

**What to build:** Attackers can no longer drive up CPU and memory use cheaply. Today, every API request, including the anonymous event list, runs an Argon2id hash (19 MiB) of the client fingerprint before authentication. With strict sessions on, it runs a second Argon2id comparison.

After this ticket:

- The fingerprint is hashed with a keyed fast hash (HMAC-SHA-256 with a server secret), and only where it is stored or compared (login, register, anonymous reserve, session checks). It is not hashed on every request. The fingerprint is a low-entropy, non-secret value, not a password, so a slow KDF adds nothing.
- The server secret is generated at first start and persisted with the server state (or config), and never logged.
- A semaphore caps how many Argon2id operations (password hashing and comparison) run at once. Requests that cannot get a slot within a short wait fail with a "busy" error, not unbounded queueing.
- The number of sessions per client is capped. When a new session goes over the cap, the oldest session is dropped.

Migration: fingerprint hashes stored under the old Argon2id scheme won't match the new HMAC. Existing sessions must keep working after an upgrade. Either treat a legacy-format fingerprint hash as matching with strict sessions off and re-store it in the new format on next use, or document clearly in the ticket's resolution that upgrading logs everyone out. Prefer the first.

**Blocked by:** 06 (request plumbing and session code changed in 03 to 06; kept sequential for a linear history).

**Status:** resolved

- [x] A request to an anonymous endpoint (for example the event list) does no Argon2id work.
- [x] Fingerprint hashing uses HMAC-SHA-256 with a server secret that persists across restarts and is never logged.
- [x] With `EXTRA_STRICT_SESSIONS` on, a matching fingerprint passes and a different one fails, using the new hash.
- [x] No more than the configured number of Argon2id operations run at once. Excess requests fail promptly with a clear error.
- [x] Sessions per client are capped (configurable, with a sensible default), and the oldest session is dropped first.
- [x] Sessions created before the upgrade keep working, or the logout-on-upgrade is documented, as decided above.
- [x] Tests cover the hash, the concurrency cap, the session cap and the migration. They pass with `-race`.

## Comments

- Resolved on `sa-07`: fingerprints are HMAC-SHA-256 hashed (secret persisted in db.gob) only at login/register/reserve/password change and session checks; Argon2id is capped by `HASH_MAX_CONCURRENT`/`HASH_QUEUE_TIMEOUT_MS` with a `server_busy` error; sessions per account capped by `MAX_SESSIONS_PER_CLIENT` (default 10, oldest dropped); pre-upgrade sessions keep working (legacy Argon2id hashes are re-stored as HMAC on next use, verified once with Argon2id when `EXTRA_STRICT_SESSIONS` is on), so no logout on upgrade.
