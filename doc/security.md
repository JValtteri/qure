# QuRe Reservation System Security Documentation

[Return Documentation Index](./README.md)

---

## Index

- [Collected Data](#collected-data)
- [Fingerprinting](#fingerprinting)
- [Access Conditions](#access-conditions)
- [Data Logging](#data-logging)
- [Why Docker](#why-docker)
- [Potential Issues](#potential-issues)

## Collected Data

|      Collected      | Reason                                                                                                                                                                                                                                                                                            |      Stored      |
| :-----------------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :--------------: |
|  email (username)   | for reservations, for delivering reservation vahvistus                                                                                                                                                                                                                                            |    plain text    |
|      password       | this should be unique and not a problem.                                                                                                                                                                                                                                                          |      hashed      |
| browser fingerprint | For added security: for the duration of a session (max 30 days) is used as a second factor to validate the session cookie used to resume sessions.<br>As the fingerprint is stored hashed, the information isn't visible to anyone and reverse engineering it would be difficult for an attacker. |      hashed      |
|         IP          | Only in case of error IP may be present in server logs. Data is only in RAM and is purger when server is restarted. This is a feature of the networking library, not our code                                                                                                                     | server log (RAM) |
|     SessionKey      | For securing active user session. The key doesn't contain any identifiable information, other than that it is unique. <br>It alone won't give access to an account. A matching fingerprint is required.\*                                                                                           |    plain text    |
|                     |                                                                                                                                                                                                                                                                                                   |                  |

*\*) This is true only if `EXTRA_STRICT_SESSIONS` is enabled. Fingerprints are hashed with HMAC-SHA-256 keyed by a server secret, so the check is cheap.*

## Fingerprinting

Backend collects standard information sent by the web browser client and forms a quasi unique fingerprint of the client. The fingerprint is hashed, so that the individual data elements can no longer be inspected. A fingerprint is generated whenever a user would resume their session (i.e. do actions while logged in). The fingerprint is compared to stored fingerprint to make sure the client is the same as the one with whom the session was formed with. This allows the server to detect if someone is trying to use someone else's session key. This is passive fingerprinting.

In active fingerprinting, JavaScript is sent to the client and run there to collect much more information about the capabilities and features of the client system. This would be more accurate, but also more invasive. It is used in the wild, but QuRe does not use active fingerprinting.

See [Cover Your Tracks by Electronic Frontier Foundation](https://coveryourtracks.eff.org/) for more information on browser fingerprinting.

|                    |   bits   |
| ------------------ | :------: |
| UserAgent          |   4.5    |
| Accepted           |   10.5   |
| Language           |   6.5    |
|         **Total:** | **21.5** |

With 21.5 bits of identifying information, you have about **2.9 million** possible combinations, though some are more common than others. It means that it's not a foolproof way to identify a single person. The data can be spoofed and it is easy to collect by any other site a user visits, but in combination with a cryptographically random session cookie, the session should be reasonably safe from brute force attacks.

## Access Conditions

| Action                 | Required authentication                       |
| ---------------------- | --------------------------------------------- |
| Login user             | **credentials** / **reservation ID**          |
| View reservations      | **credentials** OR associated **session key** |
| Modify reservation     | associated **reservation ID** only            |
| Cancel reservation     | associated **reservation ID** only            |
| View user reservations | ***                                           |
| View all reservations  | ***                                           |
| Create event           | ***                                           |
| Edit event             | ***                                           |
| Modify user            | ***                                           |
| Delete user            | ***                                           |

## Data Logging

Excessive rate limit violations are logged. Logs include the offending IP address. Behind a reverse proxy listed in `TRUSTED_PROXIES` this is the visitor's address taken from `X-Forwarded-For`, not the proxy's; see [Trusted Proxies](./configuration.md#trusted-proxies).

Access attempts to **personally identifiable information** (PII) are logged to comply with GDPR Article 33:1,3 and Article 34:6.

To comply with GDPR Article 14:3, the logs should be rotated once per month to reduce necessary manual work. This way any potentially identifyable information is not stored in the logs for longer than one month and no manual action is needed to remove the data.

## Why Docker

There are multiple reasons, but in addition to easier deployment and less "works on my machine" problems, there are significant cyber security benefits.[^1]

The Docker build provided by this repo is hardened in multiple ways:
- Docker container in itself is to a degree **isolated** from the host system.
- The [docker-compose.yml](../docker-compose.yml) explicitly drops most **kernel capabilities**.
- The system is built as a **static binary** inside a **scratch image**, meaning that the image doesn't contain anything but the binary itself.

Together these three layers of security help protect the host system from any flaw in the reservation system.

[^1]: https://trepo.tuni.fi/handle/10024/238133

## Potential Issues

- [ ] **Session keys in searchable clientsBySession map are unhashed**
- [ ] ReservationID is sometimes used as a password
    - [ ] Reservation IDs are stored unhashed
- [ ] emails are stored unencrypted
- [ ] With `EXTRA_STRICT_SESSIONS` turned off, fingerprinting is ineffective against session forgery
- [x] **Session cookie parameters need to be adjusted to achieve maximum security**
    - [x] `Secure` cookie parameter (can be turned off with `INSECURE_SESSION_COOKIE` for local development only)
    - [x] others [Cookie security](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#cookies): the server sets the cookie `HttpOnly; SameSite=Lax; Path=/` with `Max-Age`, and the key is not in response bodies
    - [x] **Cookie tossing / session fixation from a sibling subdomain or plain HTTP** (F-16, part): the session cookie is named `__Host-sessionKey`, which browsers only accept when it is `Secure`, has `Path=/` and no `Domain`, so another subdomain or a plain-HTTP page can't set or overwrite it. The trusted-device cookie, scoped to the login path, is `__Secure-trustedDevice` (must be `Secure`). The server reads only the prefixed names; a planted plain `sessionKey` or `trustedDevice` cookie is ignored. With `INSECURE_SESSION_COOKIE` (local development over plain HTTP only) the cookies can't be `Secure`, so the plain names are used and only they are read. Upgrading logs every user out once; login and logout expire the old plain `sessionKey` cookie. See [Session Cookie](./configuration.md#session-cookie)
- [ ] **Frontend has very little input validation**
    - [ ] Dates
    - [ ] Times
    - [ ] Reservation sizes
DoS attacks.
- [x] **Behind a reverse proxy every visitor had the proxy's IP** (F-03): the whole site shared one rate-limit bucket, so one script or peak traffic got everyone HTTP 429, alerts named the proxy, and the fingerprint's IP part was the same for everyone. Fixed by `TRUSTED_PROXIES`: only requests from a listed proxy take the client IP from `X-Forwarded-For` (right-most entry that isn't a trusted proxy; `X-Real-IP` only when `X-Forwarded-For` is absent), and headers from any other peer are ignored, so direct clients can't spoof their IP. It is empty by default and must be set when running behind a proxy. See [Trusted Proxies](./configuration.md#trusted-proxies)
- [ ] Number of sessions is unlimited (Risk: out of memory crash)
- [ ] Number of users is unlimited (Risk: out of memory crash)
- [ ] Request performance is low (Risk: DoS)

