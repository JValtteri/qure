# 10: Documentation states that HTTPS is required

**What to build:** Since ticket 03, the session cookie is always `Secure`, so browsers only send it over HTTPS (or to `http://localhost`). A deployment served over plain HTTP can't keep anyone logged in. The documentation must say this clearly and early, so nobody deploys or upgrades without HTTPS. No code change.

HTTPS can be provided either by a reverse proxy in front of the server (recommended, for example Caddy, which renews certificates automatically) or by the server's built-in TLS (`ENABLE_TLS` with `CERT_FILE` and `PRIVATE_KEY_FILE`). Behind a reverse proxy, the hop from the proxy to the server may be plain HTTP; the browser only needs HTTPS to the proxy.

**Blocked by:** 09 (kept sequential for a linear history).

**Status:** ready-for-agent

- [ ] The top-level README's install section and doc/setup.md state prominently (for example a bold "HTTPS is required" note) that the system only works over HTTPS, with the two ways to provide it.
- [ ] doc/configuration.md's TLS section says HTTPS is required for logins to work (not only recommended for GDPR), explains that a reverse proxy may talk plain HTTP to the server, and gives a minimal Caddy example (`reverse_proxy` to the server's port).
- [ ] The `ENABLE_TLS` table row in doc/configuration.md and server/README.md points to the TLS section and says HTTPS must be provided by this or by a reverse proxy.
- [ ] The release-notes or upgrade guidance (doc/maintanance.md or the most suitable existing place) warns that installs served over plain HTTP must add HTTPS before upgrading.
- [ ] The `INSECURE_SESSION_COOKIE` text stays: local development only.
