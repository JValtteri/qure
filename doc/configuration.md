# Configuration Manual

[Return Documentation Index](./README.md)

---

## Logo

Adding `logo.png` is optional. Adding one will replace the default logo accross the app.

## Adding local assets

If you want to add images or other assets, you can place them in `./images/`. They are mounted to a folder of the same name inside the docker container. You can embed to them in your markdown as follows.
```md
![](./images/sample-image.png)
```

## Configuring

Configuration is done with `config.json` file. A valid `config.json` is required to start the server. Config with default values is automatically created when you run the setup script.

Technically the minimum valid config is`{}`.

### Example config.json

```json
{
    "ORIGIN_URL": "localhost",
    "SERVER_PORT": "5522",
    "ENABLE_TLS": false,
    "CERT_FILE": "cert.pem",
    "PRIVATE_KEY_FILE": "privkey.pem"
}
```

If a value is not present in config.json the server uses default value. Default values should be sufficient for most cases.

| Key | default | description |
| :--: | :--: | -- |
| `ORIGIN_URL` | `"localhost"` |  |
| `SERVER_PORT` | `"5522"` | port the server is listening on |
| `ENABLE_TLS` | `"false"` | Should the server use HTTPS. HTTPS is required: provide it with this or with a reverse proxy. See [TLS](#tls) |
| `CERT_FILE` | `"cert.pem"` | Certificate file for use with HTTPS (optional) |
| `PRIVATE_KEY_FILE` | `"privkey.pem"` | Private key file for use with HTTPS (optional) |
| `SOURCE_DIR` | `"../client/dist"` | Directory where the frontend files are stored |
| `DB_FILE_NAME` | `"./db/db.gob"` | Filename for the saving server data |
| `MIN_USERNAME_LENGTH` | `4` | Minimum allowed username length |
| `MIN_PASSWORD_LENGTH` | `8` | Minimum allowed password length |
| `MAX_SESSION_AGE` | `2592000` (30 d) | Maximum session cookie lifetime |
| `MAX_SESSIONS_PER_CLIENT` | `10` | Most sessions (signed-in browsers) one account can have. A new session over the cap ends the oldest. See [Sessions](#sessions) |
| `MAX_PENDIG_RESERVATION_TIME` | `600` (10 min) | Seconds to wait for reservation confirmation |
| `RESERVATION_OVERTIME` | `3600` (1h) | Default retention on first boot: how long past its timeslot start a reservation, and past its end an event, is kept. Once the server has run, admins change it in **System settings** |
| `CLEANUP_INTERVAL_MINUTES` | `10` | Minutes between the passes that remove expired reservations, events and temporary accounts. A pass also runs at startup |
| `EXTRA_STRICT_SESSIONS` | `false` | Detect session key forgery: a session only works from the browser fingerprint it was created with. See [Sessions](#sessions) |
| `INSECURE_SESSION_COOKIE` | `false` | **Local development over plain HTTP only.** Drops the `Secure` flag from the session and trusted-device cookies, and with it their `__Host-`/`__Secure-` name prefixes. See [Session Cookie](#session-cookie) |
| `TRUSTED_PROXIES` | `[]` | IP addresses and CIDR ranges of your reverse proxies, e.g. `["127.0.0.1"]`. Only requests from these take the client IP from `X-Forwarded-For`. Set this when running behind a proxy. See [Trusted Proxies](#trusted-proxies) |

#### Advanced Server Settings

You should not need to modify these settings.

| Key | default | description |
| :--: | :--: | -- |
| `MAX_THREADS` | `0` | Maximum allowed concurrent threads. Zero = automatic |
| `RATE_LIMIT_PER_MINUTE` | `60` | Maximum allowed requests/minute per client  |
| `RATE_LIMIT_PER_MINUTE_EVENT` | `120` | Maximum allowed requests/minute per client (event info requests) |
| `RATE_LIMIT_BURST` | `5` |  Maximum allowed burst (on top of base limit) |
| `RATE_LIMIT_RESET_MINUTES` | `60` |  Interval to clear reset limiters (to purge old clients and reset counters) |
| `RATE_LIMIT_ALERT` | `300`  |  Exceeding this number of blocked requests triggers an alert in log with offending IP address and blocked request count at last limit reset |
| `REQUEST_SIZE_LIMIT` | `30720` | Maximum allowed request size in bytes. This is to protect from excessively large requests |
| `LOGIN_THROTTLE_MAX_FAILURES` | `5` | Consecutive failed logins to one account before further attempts are refused for a while. See [Login Throttle](#login-throttle) |
| `LOGIN_THROTTLE_BASE_SECONDS` | `30` | First login back-off window. Doubles with each further failure |
| `LOGIN_THROTTLE_MAX_SECONDS` | `300` (5 min) | Cap for the login back-off window |
| `LOGIN_THROTTLE_MAX_ENTRIES` | `10000` | Most accounts (emails) the login throttle tracks at once |
| `TRUSTED_DEVICE_DAYS` | `90` | Days a trusted-device cookie, set by a successful login, stays valid. See [Trusted Devices](#trusted-devices) |
| `TRUSTED_DEVICE_MAX_FAILURES` | `3` | Consecutive failed logins allowed with one trusted-device cookie before its own back-off starts |
| `HASH_MAX_CONCURRENT` | `0` | Most password hashing operations (Argon2id) running at once. Zero = one per thread in use. See [Password Hashing Limit](#password-hashing-limit) |
| `HASH_QUEUE_TIMEOUT_MS` | `1000` | Milliseconds a request waits for a free password hashing slot before failing as busy |

There are even more advanced settings that have not been documented here. You can find them in the source [config.go](./internal/config/config.go). The reason they are not documented is you really shouldn't modify them. Changeing them may be detrimental to security or break compatability with previously saved data.

##### Times are expressed in seconds unless stated otherwise

---

## Detailed Descriptions

#### TLS

**HTTPS is required.** The session cookie is always `Secure`, so browsers only send it over HTTPS (and to `http://localhost`). On a site served over plain HTTP nobody can stay logged in. Besides, to comply with **GDPR** and other security legislation, it is practically **mandatory to use TLS** on any open web facing service that handles personally identifiable data (PID).

This server supports TLS directly, but you must supply valid `cert.pem` and `privkey.pem` for it to work. This can be done manually, and there are tools for that.

The recommended approach, however, is to use a reverse proxy, like [caddy](https://caddyserver.com/docs/quick-starts/reverse-proxy) or [nginx](https://docs.nginx.com/nginx/admin-guide/web-server/reverse-proxy/). They can handle certificates automatically for traffic going through them. The browser only needs HTTPS to the proxy. When the proxy runs on the same machine as the server, the proxy may talk plain HTTP to the server, and `ENABLE_TLS` stays `false`. When the traffic between them crosses a network, encrypt that hop too (see [Caddy on another machine](#caddy-on-another-machine)).

Pick the setup that matches yours:

| Setup | `ENABLE_TLS` | `TRUSTED_PROXIES` | Published port (`docker-compose.yml`) |
| --- | --- | --- | --- |
| [Caddy on the same host](#caddy-on-the-same-host) | `false` | `127.0.0.1`, `::1`, or the Docker network's range | `127.0.0.1:8080:5522` (loopback only) |
| [Caddy on another machine](#caddy-on-another-machine) | `true`, self-signed certificate | Caddy's LAN address | `<LAN address>:8080:5522`, firewalled to Caddy |
| [Built-in TLS, no proxy](#built-in-tls-in-docker-no-proxy) | `true`, public certificate | `[]` | `443:5522` (all addresses) |

Behind a reverse proxy, always set [`TRUSTED_PROXIES`](#trusted-proxies) so the server sees each visitor's own IP address instead of the proxy's.

##### Caddy on the same host

A minimal `Caddyfile`, with the server on its default port `5522`:

```
reserve.example.com {
    reverse_proxy localhost:5522
}
```

With Docker, proxy to the published port instead (`localhost:8080` with the default `docker-compose.yml`), and publish it on loopback only, so the server can only be reached through Caddy:

```yaml
ports:
  - "127.0.0.1:8080:5522"
```

Then set `TRUSTED_PROXIES` as described under [Trusted Proxies](#trusted-proxies): `["127.0.0.1", "::1"]` without Docker, the Docker network's range with it.

##### Caddy on another machine

Here the server's port must be reachable from the Caddy machine, so it can't be published on loopback. Three things change.

**1. Publish the port on the LAN address only, and firewall it to Caddy.** In the examples below the server's host is `192.168.1.20` and Caddy's is `192.168.1.10`.

```yaml
ports:
  - "192.168.1.20:8080:5522"   # the server host's LAN address, not all addresses
```

Ports published by Docker bypass the host firewall's ordinary rules (ufw, firewalld). Restrict them in Docker's `DOCKER-USER` chain instead. Docker has already rewritten the destination to the container port there, so match `5522`, not `8080`:

```sh
iptables -I DOCKER-USER -p tcp --dport 5522 ! -s 192.168.1.10 -j DROP
```

Make the rule persistent with your distribution's usual tool (e.g. `iptables-persistent`).

**2. Trust Caddy's LAN address.** For connections from another machine Docker keeps the real source address, so the server sees Caddy's address, not the Docker network's:

```json
"TRUSTED_PROXIES": ["192.168.1.10"]
```

**3. Encrypt the hop between Caddy and the server.** Over plain HTTP, session cookies and passwords would cross your network unencrypted. Give the server a self-signed certificate and have Caddy trust exactly that certificate. Visitors never see it: their browser only sees Caddy's public certificate, so the session cookie works as usual.

Create the certificate next to `docker-compose.yml`. The container runs as user `10001`, group `20002`, which must be able to read the key:

```sh
mkdir -p certs
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -days 3650 \
    -subj "/CN=qure.internal" -addext "subjectAltName=DNS:qure.internal" \
    -keyout certs/privkey.pem -out certs/cert.pem
sudo chown 10001:20002 certs/privkey.pem certs/cert.pem
chmod 600 certs/privkey.pem
```

Mount the folder and enable TLS. Relative paths are resolved from `/app/server`, the container's working directory:

```yaml
volumes:
  - ./certs/:/app/server/certs/:ro
```

```json
"ENABLE_TLS": true,
"CERT_FILE": "certs/cert.pem",
"PRIVATE_KEY_FILE": "certs/privkey.pem"
```

Copy `certs/cert.pem` (never the key) to the Caddy machine, e.g. as `/etc/caddy/qure-cert.pem`, and proxy over HTTPS:

```
reserve.example.com {
    reverse_proxy https://192.168.1.20:8080 {
        transport http {
            tls_trust_pool file /etc/caddy/qure-cert.pem
            tls_server_name qure.internal
        }
    }
}
```

`tls_server_name` must match the certificate's `subjectAltName`. Older Caddy versions use `tls_trusted_ca_certs /etc/caddy/qure-cert.pem` in place of `tls_trust_pool`. Don't use `tls_insecure_skip_verify`: it accepts any certificate, so anyone on the network could impersonate the server.

The server reads its certificate only at startup. The example certificate is valid for 10 years. If you replace it, restart the server (`docker compose restart`) and copy the new `cert.pem` to Caddy.

##### Built-in TLS in Docker, no proxy

The server faces the internet directly, so publish its port on all addresses. Run it on `443` so visitors don't need a port number in the address:

```yaml
ports:
  - "443:5522"
volumes:
  - ./certs/:/app/server/certs/:ro
```

```json
"ENABLE_TLS": true,
"CERT_FILE": "certs/fullchain.pem",
"PRIVATE_KEY_FILE": "certs/privkey.pem",
"TRUSTED_PROXIES": []
```

Leave `TRUSTED_PROXIES` empty: there is no proxy, and Docker passes each visitor's own address through to the server.

You need a certificate a browser accepts, e.g. from Let's Encrypt with [certbot](https://certbot.eff.org/). Two things to watch:

- **File permissions.** The container runs as user `10001`, group `20002`. certbot's `privkey.pem` is readable by root only, so mounting `/etc/letsencrypt` directly fails. Copy the files into `./certs` with the right owner instead.
- **Renewal needs a restart.** The server reads its certificate only at startup, so a renewed certificate takes effect only after `docker compose restart`.

A certbot deploy hook does both after every renewal. Save it as `/etc/letsencrypt/renewal-hooks/deploy/qure.sh`, make it executable, and run it once by hand (with `RENEWED_LINEAGE=/etc/letsencrypt/live/reserve.example.com`) for the first certificate:

```sh
#!/bin/sh
set -e
cd /path/to/qure
install -o 10001 -g 20002 -m 0600 "$RENEWED_LINEAGE/privkey.pem"   certs/privkey.pem
install -o 10001 -g 20002 -m 0644 "$RENEWED_LINEAGE/fullchain.pem" certs/fullchain.pem
docker compose restart
```

Limitations compared to a reverse proxy:

- The server doesn't listen on port 80, so `http://` addresses don't redirect to `https://`. Visitors must type or follow an `https://` link.
- Unless Docker's IPv6 support is enabled, IPv6 visitors reach the container through Docker's userland proxy and all appear to come from the Docker network's gateway address. They then share one [Rate Limiter](#rate-limiter) bucket and one IP in the session fingerprint. If you expect many IPv6 visitors, enable IPv6 in Docker or use a reverse proxy.

#### Trusted Proxies

Behind a reverse proxy every request reaches the server from the proxy's address. Unless the server is told to trust the proxy, the [Rate Limiter](#rate-limiter) puts the whole site into one bucket (one busy script, or ordinary peak traffic, gets everyone HTTP 429), rate-limit alerts and log lines name the proxy, and the IP part of the session fingerprint is the same for everyone.

`TRUSTED_PROXIES` lists the addresses your proxies connect to the server from: single IP addresses and CIDR ranges, IPv4 or IPv6. It is empty by default.

- When a request comes from an address in the list, the client IP is the right-most `X-Forwarded-For` entry that is not itself in the list. That way a chain of several trusted proxies works, and whatever a client wrote into the header itself (left of the entries your proxies added) is ignored. If every entry is in the list, the right-most entry is used (the one your proxy added; a client can't choose it). If the header is present but unusable (over 4096 bytes, or an entry that isn't an IP address), the proxy's own address is used. `X-Real-IP` is used only when the request has no `X-Forwarded-For` header at all, because a client can set it and some proxies pass it through unchanged; without either header the proxy's own address is used.
- When a request comes from any other address, both headers are ignored and the client IP is the connecting address. A client that connects directly can't fake its IP.

The resolved client IP is used by the rate limiter, the session fingerprint, the rejected-request log line and rate-limit alerts. Login throttling is per account and per trusted device, not per IP, so it is not affected.

A malformed entry (anything that isn't an IP address or a CIDR range, such as a host name) stops the server at startup with an error that names the entry.

**Never list addresses that untrusted clients can connect from.** Anyone connecting from a listed address can set their IP to anything, and so dodge the rate limiter and fake log entries. List only your proxies, never a public range, `0.0.0.0/0` or `::/0`, and make sure the server's port can only be reached through the proxy.

**Caddy on the same host.** Caddy connects from `127.0.0.1` (`::1` if you proxy to `[::1]`). Caddy v2.5 and later sets `X-Forwarded-For` to the client's address and drops any `X-Forwarded-For` the client sent, unless you configure Caddy's own `trusted_proxies`. No change to the Caddyfile above is needed.

```json
"TRUSTED_PROXIES": ["127.0.0.1", "::1"]
```

**Caddy on another machine.** Trust Caddy's own LAN address, e.g. `["192.168.1.10"]`, also when the server runs in Docker: for connections from another machine Docker keeps the real source address. See [Caddy on another machine](#caddy-on-another-machine) for the firewall rule and the encrypted hop.

**Docker, proxy on the same host.** When the server runs in a container, the proxy's requests come from the Docker network: from the network's gateway when a proxy on the host connects to a published port, or from the proxy container's address when the proxy runs in a container on the same network. Trust that network's range. Find it with:

```sh
docker network ls                       # find the network, e.g. qure_default (Compose names it <project>_default)
docker network inspect qure_default --format '{{range .IPAM.Config}}{{.Subnet}} {{end}}'
```

The default `bridge` network is usually `172.17.0.0/16`; Compose networks are usually `172.18.0.0/16` or higher. For example:

```json
"TRUSTED_PROXIES": ["172.18.0.0/16"]
```

With a proxy on the host, publish the port on the loopback address only (`ports: ["127.0.0.1:8080:5522"]` in `docker-compose.yml`). If the port is published on all addresses, visitors who connect to it directly also arrive from the gateway address, and could then fake their IP.

**nginx.** nginx doesn't set the header by default. Append the client address to it:

```
location / {
    proxy_pass http://127.0.0.1:5522;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}
```

and trust nginx's address, e.g. `"TRUSTED_PROXIES": ["127.0.0.1"]`.

**Sessions.** Turning `TRUSTED_PROXIES` on changes the IP part of the session fingerprint from the proxy's address to the visitor's. With [`EXTRA_STRICT_SESSIONS`](#sessions) on, sessions created before the change no longer match, so everyone logged in behind the proxy has to log in once more. With it off, nothing changes for users.

#### Account Policy

`MIN_USERNAME_LENGTH` allows you to set the minimum allowed username length

`MIN_PASSWORD_LENGTH` allows you to set the minimum allowed password length. This does not affect existing passwords.

`MAX_SESSION_AGE` how long can a user stay logged in before having to login again.

#### Session Cookie

The server sets the session cookie itself when a session is created or rotated (login, registration, a reservation made without an account, and password change), and clears it on logout and when the user deletes their account. The cookie is named `__Host-sessionKey` and is `HttpOnly; Secure; SameSite=Lax; Path=/` with no `Domain`, and its `Max-Age` is `MAX_SESSION_AGE`. Scripts in the page cannot read it, and the session key never appears in API response bodies.

The `__Host-` prefix matters: browsers only accept a cookie with that name if it is `Secure`, has `Path=/` and has no `Domain`. So a page on a sibling subdomain, or anything served over plain HTTP, cannot set or overwrite the session cookie (cookie tossing, session fixation). The server reads only `__Host-sessionKey`; a cookie named plain `sessionKey` is ignored, because accepting it would let an attacker who can plant one get around the protection.

Browsers only send a `Secure` cookie over HTTPS (and to `http://localhost`). If you develop against the server over plain HTTP on another host name or address, set `INSECURE_SESSION_COOKIE` to `true` so logging in works there. A `__Host-` cookie must be `Secure`, so in that mode, and only then, the cookie is named plain `sessionKey` (without `Secure`), and the server reads only that name.

**Upgrading:** earlier versions named the cookie `sessionKey` in every mode. After upgrading, users who were logged in are logged out once and have to log in again. Login and logout responses also expire any leftover plain `sessionKey` cookie, so it doesn't linger in the browser.

**Never set `INSECURE_SESSION_COOKIE` on a deployed server.** Without `Secure`, the session cookie can be sent, and stolen, over an unencrypted connection. Use TLS, either directly or through a reverse proxy, and leave this setting at its default `false`.

#### Login Throttle

Failed logins are counted per account (per email as typed, whether or not an account exists). After `LOGIN_THROTTLE_MAX_FAILURES` consecutive failures, further logins to that account are refused, even with the correct password, for `LOGIN_THROTTLE_BASE_SECONDS`. Each further failure after a window doubles the window, up to `LOGIN_THROTTLE_MAX_SECONDS`. A refused login gets the `too_many_attempts` error with the number of seconds until the next attempt is allowed, and the login form shows "Too many login attempts. Try again in …". This does not reveal which emails have accounts: an unknown email that has failed as often gets exactly the same reply. A wrong password and an unknown email still get the same generic failure. A successful login resets the counter.

A login in progress counts against the account's remaining attempts until it finishes, so parallel logins can't together get more guesses than `LOGIN_THROTTLE_MAX_FAILURES` (or more than one after a back-off window).

The throttle never locks an account out permanently. It is kept in memory only, so a restart clears it. An account's failures are forgotten after it has had no login attempt for four times `LOGIN_THROTTLE_MAX_SECONDS`. At most `LOGIN_THROTTLE_MAX_ENTRIES` accounts are tracked. When full, forgotten entries are removed first; an account with recorded failures is never evicted, so trying many other emails can't reset its counter. If every tracked account has recorded failures, logins to accounts not yet tracked are refused with the same `too_many_attempts` error until entries are forgotten; the retry time is when the oldest tracked entry will be forgotten. This favours resistance to password guessing over availability: an attacker who keeps the table full of failing emails can delay other users' logins, but never gets untracked guesses. Raise `LOGIN_THROTTLE_MAX_ENTRIES` to make that harder. With the default `LOGIN_THROTTLE_MAX_SECONDS` of 300 seconds, the longest such wait is 20 minutes. Logins from a trusted device (below) are not affected by a full table.

Logins to other accounts are not affected. A login with an unknown email does the same password hashing work as one with a known email, so response times don't reveal which emails have accounts.

##### Trusted Devices

Anyone who knows an email can lock that account out by failing logins to it. So that the real user can still log in, a successful login also sets a trusted-device cookie in that browser (the OWASP "device cookie" defence). A later login from that browser with a valid cookie for the account being logged into skips the account's throttle: neither a lockout nor a full table refuses it, and its failures don't count against the account. Instead each cookie has its own allowance of `TRUSTED_DEVICE_MAX_FAILURES` consecutive failures, after which the same doubling back-off applies to that cookie only, so a stolen cookie gives very few guesses. A successful login from a trusted device doesn't reset the account's counter, so it doesn't give an attacker fresh guesses either. Per-cookie failures are kept in a separate table of the same size and windows. If that table is full and can't track a cookie, the login is throttled by account, as if no cookie had been sent: someone filling the table with cookies of their own can't lock others out with it. A login without a valid cookie (none, expired, tampered with, or for another account) is throttled exactly as described above.

The cookie is named `__Secure-trustedDevice`, is `HttpOnly; Secure; SameSite=Strict` and is only sent to the login endpoint (`Path=/api/user/login`). Being scoped to that path, it can't use the `__Host-` prefix (which requires `Path=/`); the `__Secure-` prefix still makes browsers refuse it unless it is `Secure`, so it can't be planted over plain HTTP. The server reads only that name. With `INSECURE_SESSION_COOKIE` set it is named plain `trustedDevice` and is not `Secure`, like the session cookie, and the server reads only that name. Its `Max-Age` is `TRUSTED_DEVICE_DAYS` days. It names the account by its internal ID, never its email, and carries a random value and its issue time, signed with the server's persisted secret. Every successful login replaces it with a fresh one.

Changing the password (by the user or an admin reset) and deleting the account invalidate every trusted-device cookie issued for it before: the signature covers the account's stored password hash, which changes with every new password. The cookie is checked against the secret saved with the server state, so cookies stay valid across restarts.

#### Sessions

Each login, registration and reservation made without an account creates a session. An account keeps at most `MAX_SESSIONS_PER_CLIENT` sessions; when a new one goes over the cap, the oldest session is ended and that browser has to log in again.

With `EXTRA_STRICT_SESSIONS` on, every request checks that it comes from the same browser fingerprint (request headers and address) as the session was created with, and ends the session if not. The fingerprint is hashed with HMAC-SHA-256, keyed by a random server secret. The secret is generated on first start and saved with the server data in `DB_FILE_NAME`, so sessions survive restarts. It is never logged. Keep the data file private: anyone with it could link fingerprint hashes to browsers.

Upgrading from a version that hashed fingerprints with Argon2id keeps existing sessions working. With `EXTRA_STRICT_SESSIONS` off, an old session takes the hash of the fingerprint it is next used with. With it on, the old hash is checked once (one Argon2id comparison) and then replaced with the new hash. Data files from older versions load as before; the server creates a secret and saves it with the next save.

#### Password Hashing Limit

Passwords are hashed with Argon2id, which uses about `HASH_MEMORY` KiB of memory and noticeable CPU per operation. To keep a burst of logins from exhausting the server, at most `HASH_MAX_CONCURRENT` hashing operations (password hashing and comparison) run at once. A request that cannot get a free slot within `HASH_QUEUE_TIMEOUT_MS` fails with the `server_busy` error, and the user can retry. A busy login does not count as a failed login for the [Login Throttle](#login-throttle). Requests that don't check a password, such as listing events, do no Argon2id work.

#### Rate Limiter

If the server can't keep up with the incoming requests, it's memory useage will spike rapidly, resulting in eventual crash, unless requests stop. The memory useage is very slow to recover, leaving the server extra vulnerable if a heavy load resumes. For this reason it's important for the rate limiter to be configured correctly.

To protect the server from DoS attacks - intentional or otherwise - the server backend implements an IP based rate limiter. Behind a reverse proxy, set [`TRUSTED_PROXIES`](#trusted-proxies), or all visitors share the proxy's limit. The defaults should be fine for most hardware and use cases, but you should monitor the RAM useage under high load conditions to assess if adjustments are necessary.

`RATE_LIMIT_BURST` Sets the maximum allowed initial burst of requests. This needs to be large enough to cover the simultanous requests the frontend may send. The default value should be fine.

`RATE_LIMIT_PER_MINUTE_EVENT` Maximum allowed event requests/minute per client, afte the burst quota is consumed. Exceeding this limit will block the IP, until the request rate is below the limit.

Event requests are sent, when ever a user clicks on an event in the list. This is the most common type of event the user will create and is only limited by how fast the user can click.

`RATE_LIMIT_PER_MINUTE` Maximum allowed requests/minute per client. This applies to all other API requests. These requests are much more rare and it is difficult for a legitimate user to achieve high rates, so this limit can be set much lower than `RATE_LIMIT_PER_MINUTE_EVENT`

`RATE_LIMIT_RESET_MINUTES` Rate limiter memory is cleared after this many minutes. This purges old clients and resets counters. Any IP won't be blocked longer than this.

`RATE_LIMIT_ALERT` Exceeding this number of blocked requests triggers an alert in log with offending IP address, along with the blocked request count at last limit reset. This should be high enough that a legitimate user will never trigger this, but low enough that abuse is logged. The limit is in relation to `RATE_LIMIT_RESET_MINUTES`, so they should be changed together.
