# 0001: Operational settings are runtime state; deployment config stays frozen

Status: accepted

## Context

`config.json` is loaded once at startup and frozen. `config.go` stated that
there is intentionally no runtime config reload: a value read at startup never
changes during a run, which keeps request handling simple and free of races.

Some values are operational choices an administrator wants to change without
editing a file on the server and restarting it: the default gap between
timeslots in the event editor, how long expired entries are kept, and the most
seats one user may hold.

## Decision

Split the settings in two:

- **Deployment config** (ports, TLS, paths, hashing, rate limits, session and
  cookie settings, trusted proxies) stays in `config.json`, is read once at
  startup and stays frozen. There is still no runtime reload of it.
- **Operational settings** become a `SystemSettings` record owned by the
  `state` package, behind its own lock, and persisted in the database file
  with the rest of the state (`saveload.PersistedStore.Settings`). Full
  administrators read and change them through `POST`/`PUT /api/admin/settings`.
  `POST /api/settings` serves the subset any visitor may read.

On first boot, and when a database file saved before settings existed is
loaded, the settings are seeded from defaults (built-in values, or values in
`config.json` where a setting has a config counterpart). Once settings are
stored in the database, the stored values win over `config.json`.

A successful update saves the state at once, so a change survives a crash.

## Consequences

- Changing a config.json value that seeds a setting does not change a setting
  already stored in the database; the administrator changes it in the UI.
- Code that needs an operational setting reads it from `state.GetSettings()`
  on each use, never caches it from startup.
- Every setting is validated on the server with range caps before it is stored.
