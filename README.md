# QuRe Registration system with Queuing

[![Frontend Tests](https://github.com/JValtteri/qure/actions/workflows/frontend-tests.yml/badge.svg)](https://github.com/JValtteri/qure/actions/workflows/frontend-tests.yml)
[![Backend Tests](https://github.com/JValtteri/qure/actions/workflows/backend-tests.yml/badge.svg)](https://github.com/JValtteri/qure/actions/workflows/backend-tests.yml)
[![Docker Image Build](https://github.com/JValtteri/qure/actions/workflows/build-docker-image.yml/badge.svg)](https://github.com/JValtteri/qure/actions/workflows/build-docker-image.yml)

![Frontend Coverage](https://github.com/JValtteri/qure/blob/badges/.badges/main/frontend-coverage-badge.svg)
![Backend Coverage](https://github.com/JValtteri/qure/blob/badges/.badges/main/backend-coverage-badge.svg)

## Description

Reservation System Template. A free, [open source](LICENSE) implementation of a reservation system. Easily adaptable to the needs of the user or organization.

A particular focus is in ensuring the system is provably compliant with GDPR and relevant law.

![screenshot](images/Screenshot.png)


## Index

- [Description](#description)
- [Components](#components)
- [Deploying](#deploying)
- [Copyright Notice](#copyright-notice)

#### See also:

- [**Documentation**](./doc/README.md)
    - [Dev Documentation](./doc/dev.md)
    - [Licenses](./doc/licenses/README.md)
- **QuRe**
    - [Frontend Documentation](./client/README.md)
    - [Backend Documentation](./server/README.md) |


## Components

|       | [Frontend](./client/README.md) | [Backend](./server/README.md) |
| ----- | :-------------------: | :----: |
| Lang  | TypeScript <br> React |   Go   |
| vers. | >=5.8.3 <br> >=19.1.1 | >=1.25 |

## Deploying

```diff
- Project is in Alpha stage and its documentation is progress.
- Some features may be incomplete and/or not fully documented.
```

There are two docker image variants available:
- `ghcr.io/JValtteri/qure:latest`
- `ghcr.io/JValtteri/qure:dev`

`latest` is the newest stable **release**, intended for production use. `dev` is the tip of the main branch, which - following proper practices - should be stable, but is intended as deployment test prior to proper release.

> **HTTPS is required.** The session cookie is only sent over HTTPS, so logging in does not work on a site served over plain HTTP. Provide HTTPS either with a reverse proxy in front of the server (recommended, e.g. [Caddy](https://caddyserver.com/docs/quick-starts/reverse-proxy), which renews certificates automatically) or with the server's built-in TLS (`ENABLE_TLS`). See [TLS](./doc/configuration.md#tls).

### Run setup:
The recommended procedure for deploying using **Docker** is to run the setup script. This ensures you have the necessary **folder structure**, **users** and **config templates** ready.

```
curl -fsSL "https://raw.githubusercontent.com/JValtteri/qure/refs/heads/main/setup.sh | sh"
```

#### See [Documentation](./doc/README.md#deploying-with-docker) for details

## Copyright Notice

See [doc/licenses](.doc/licenses/README.md)
