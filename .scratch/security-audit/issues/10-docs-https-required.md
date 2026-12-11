# 10: Documentation states that HTTPS is required

**What to build:** Since ticket 03, the session cookie is always `Secure`, so browsers only send it over HTTPS (or to `http://localhost`). A deployment served over plain HTTP can't keep anyone logged in. The documentation must say this clearly and early, so nobody deploys or upgrades without HTTPS. No code change.

HTTPS can be provided either by a reverse proxy in front of the server (recommended, for example Caddy, which renews certificates automatically) or by the server's built-in TLS (`ENABLE_TLS` with `CERT_FILE` and `PRIVATE_KEY_FILE`). Behind a reverse proxy, the hop from the proxy to the server may be plain HTTP; the browser only needs HTTPS to the proxy.

**Blocked by:** 09 (kept sequential for a linear history).

**Status:** resolved

- [x] The top-level README's install section and doc/setup.md state prominently (for example a bold "HTTPS is required" note) that the system only works over HTTPS, with the two ways to provide it.
- [x] doc/configuration.md's TLS section says HTTPS is required for logins to work (not only recommended for GDPR), explains that a reverse proxy may talk plain HTTP to the server, and gives a minimal Caddy example (`reverse_proxy` to the server's port).
- [x] The `ENABLE_TLS` table row in doc/configuration.md and server/README.md points to the TLS section and says HTTPS must be provided by this or by a reverse proxy.
- [x] The release-notes or upgrade guidance (doc/maintanance.md or the most suitable existing place) warns that installs served over plain HTTP must add HTTPS before upgrading.
- [x] The `INSECURE_SESSION_COOKIE` text stays: local development only.

## Comments

- Resolved: "HTTPS is required" notes added to README.md, doc/setup.md, doc/configuration.md (TLS section with Caddy example, `ENABLE_TLS` row), server/README.md and an upgrade warning in doc/maintanance.md (no release-notes file exists).
- Later change (user decision): the plain-HTTP hop from the proxy to the server is now allowed only when the proxy runs on the same host; a proxy on another machine must use TLS to the server too. See doc/configuration.md#tls.
