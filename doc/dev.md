# QuRe Reservation System Documentation

[Return Documentation Index](./README.md)

---

## Index

- [Index](#index)
- [Dependencies](#dependencies)
- [Setting Up a Dev Enviroment](#setting-up-dev-enviroment)
- [Security](#security)
- [Data Persistance](#data-persistance)
- [Architecture](#architecture)
- [Open Issues](#open-issues)

## Dependencies

|       | [Frontend](./client/README.md) | [Backend](./server/README.md) |
| ----- | :-------------------: | :----: |
| Lang  | TypeScript <br> React |   Go   |
| vers. | >=5.8.3 <br> >=19.1.1 | >=1.25 |
| Tools | npm, Vite             |        |

## Setting up dev enviroment

**READMEs of [frontend](../client) and [backend](../server) have specific instructions for how to setup each dev envirnoment.**

This project uses Vite for frontend development. It handles building and updating the Dev build, as well as building the release version.

The frontend dev server and backend server are preconfigured to communicate with each other, to allow testing of the API calls between them. No further configuration is required.

**To run the test server, follow the instructions below.**

1. In client/ folder run:
    1. `npm install`
    1. `npm run dev`
1. In server/ folder run:
    1. `go run .`

Access the app at [`http://localhost:5173/`](http://localhost:5173/)

The session cookie is `Secure` by default. Browsers accept it on `http://localhost`, but if you reach the dev server over plain HTTP from another host name or address (or a browser that does not treat `localhost` as secure), add `"INSECURE_SESSION_COOKIE": true` to your local `config.json` (the cookie is then named plain `sessionKey` instead of `__Host-sessionKey`). Never set it on a deployed server; see [Session Cookie](./configuration.md#session-cookie).

**See also detailed documentation:**
- [**Frontend Documentation**](../client/README.md)
- [**Backend Documentation**](../server/README.md)

## Configuring the server

[**Configuration manual**](./configuration.md)

## Releases

1. **Passing unit tests are a requirement for merging to main (rebase preferred).**
1. **Merging to main triggers a docker build. The image is tagged `dev`. It should be considered a *release candidate* for doing test deployments.**
1. **Releases are created manually, once satisfied `main` is ready for release. On release, a new docker build is triggered, this time tagged as `latest` and `vX.X.X` according to the latest release tag.**

---

## Security

See [Security Document](./security.md)

## Data Persistance

As of writing, persistence is handled by `internal/saveload`. Saveload uses flat GOB-files. Implementation is used by used by `internal/state/persistance_api.go`. It should be easy to swap the implementation to a more serious databace, if need be.

Currently the entire state is held in memory and is only saved in file for persistence before shutdowns.

## Architecture

![](../images/QuReDiagram.drawio.svg)
###### *Status on Feb 04th 2026*

## Open Issues

See [issues.md](./issues.md)
