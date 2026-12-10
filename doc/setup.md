## Deploying With Docker

[Return Documentation Index](./README.md)

---

### Setup

> **HTTPS is required.** The session cookie is only sent over HTTPS, so logging in does not work on a site served over plain HTTP. Provide HTTPS either with a reverse proxy in front of the server (recommended, e.g. Caddy, which renews certificates automatically) or with the server's built-in TLS (`ENABLE_TLS` with `CERT_FILE` and `PRIVATE_KEY_FILE`). See [TLS](./configuration.md#tls).

- **Prerequisites:**
    - docker
    - curl
    - a reverse proxy providing HTTPS, or a certificate and private key for the built-in TLS

1. run `curl -fsSL "https://raw.githubusercontent.com/JValtteri/qure/refs/heads/main/setup.sh" | sh`
1. configure `config.json` as necessary
    - mount settings
    - port number
1. Add your custom `logo.png` *(optional)*
1. Run `docker compose up`
1. Read the log output for any issues
1. Copy the initial admin password from the logs
1. Log in with the admin credentials and change the password.
1. Press `D` to detach from server console


#### Folder structure:
```
qure
 ├─ docker-compose.yml
 ├─ config.json
 ├─ db
 │  └─ db.gob
 ├─ logo.png   (optional)
 └─ images     (optional)
    └─ ...
```

### Configuration

**See [Configuration Manual](./configuration.md)**


**For server commands, see [Server Maintanance Manual](./maintanance.md)**
