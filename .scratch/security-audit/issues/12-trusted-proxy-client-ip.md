# 12: Real client IP behind a trusted reverse proxy (F-03)

**What to build:** Behind a reverse proxy such as Caddy, rate limiting, fingerprints and logs use each visitor's real IP, not the proxy's.

Today the rate limiter, the session fingerprint and log lines use the TCP peer address. Behind a proxy that is always the proxy, so the whole site shares one rate-limit bucket (`baseRule`: 30 requests a minute plus a small burst). One script, or ordinary peak traffic, gets everyone HTTP 429. Rate-limit alerts name the proxy, and the fingerprint's IP part is the same for everyone.

Add a `TRUSTED_PROXIES` setting: a list of IP addresses and CIDR ranges, empty by default. Only when the TCP peer is in that list does the server take the client IP from the `X-Forwarded-For` header, using the right-most entry that is not itself a trusted proxy. If that header is missing or has no usable entry, it falls back to `X-Real-IP`, and then to the peer address. Headers from peers not in the list are always ignored, so a direct client can't spoof its IP. Malformed entries are ignored safely.

Every place that uses the client IP goes through this one function: the IP rate limiter, the session fingerprint, the rejected-request log line, and rate-limit alerts.

**Blocked by:** 11 (kept sequential for a linear history).

**Status:** resolved

- [x] With `TRUSTED_PROXIES` empty (default), the client IP is the peer address, and `X-Forwarded-For` / `X-Real-IP` are ignored.
- [x] With the peer in `TRUSTED_PROXIES`, the client IP is the right-most `X-Forwarded-For` entry that isn't a trusted proxy. Chains through several trusted proxies work.
- [x] A peer not in `TRUSTED_PROXIES` can't change its client IP with either header.
- [x] Missing, empty or malformed headers fall back safely (X-Real-IP, then the peer address). Malformed `TRUSTED_PROXIES` entries fail config validation with a clear message.
- [x] The rate limiter gives two clients behind the same trusted proxy separate buckets.
- [x] The fingerprint, the rejected-request log line and rate-limit alerts use the resolved client IP.
- [x] doc/configuration.md documents `TRUSTED_PROXIES`, with examples for Caddy on the same host (`127.0.0.1`), for Docker (the bridge network range, and how to find it), and for nginx (`proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for`). It warns never to list addresses that untrusted clients can connect from. doc/security.md is updated for F-03.
- [x] Server tests cover the above.

## Comments

- Resolved on `sa-12`: new `internal/clientip` package (`TRUSTED_PROXIES`, validated at config load) is the single client-IP source for the rate limiter (and its alerts), fingerprint and rejected-request log; documented in doc/configuration.md#trusted-proxies and doc/security.md.
