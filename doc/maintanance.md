## Server Maintanance Manual

[Return Documentation Index](./README.md)

---

| Task                  | Command               |
| :--                   | :--                   |
| start the server      | `docker compose up`   |
| stop the server       | `docker compose down` |
| view server logs<br>(including access logs) | `docker logs qure` |
| update and restart    | `./update.sh`         |
| pull latest container | `docker compose pull` |

**Note:** As the server is stopped, the container is removed and **logs are wiped.**

**Before updating:** the server now requires HTTPS, as the session cookie is only sent over HTTPS. If your install is served over plain HTTP, add HTTPS (a reverse proxy or the built-in TLS) **before** updating, or nobody can log in after the update. See [TLS](./configuration.md#tls).

**Before updating:** the session cookie has been renamed `__Host-sessionKey` (see [Session Cookie](./configuration.md#session-cookie)), so every logged-in user is logged out once by the update and has to log in again. Trusted-device cookies are also renamed, so the first login after the update counts against the account's login throttle as usual. Consider updating at a quiet time.
