# 01 Runtime system settings store and API

Status: open
Blocked by: none

See spec § Runtime system settings.

- `state`: `SystemSettings` struct, `settingsMu`, `GetSettings()`, `UpdateSettings(s)`; seeded from config defaults when absent.
- `saveload.PersistedStore.Settings`; include in `EncodeGob`/`Load` (old files load with defaults).
- `middleware`: `SettingsRequest` + `Validate` (ranges), `GetSettings`, `UpdateSettings` (adminAuthority), `GetPublicSettings`.
- Routes: `POST /api/admin/settings`, `PUT /api/admin/settings`, `POST /api/settings`. Save after update.
- New config `CLEANUP_INTERVAL_MINUTES` (used by 03); update `config.json.example`.
- ADR `docs/adr/0001-runtime-system-settings.md`; adjust the "no runtime reload" comment in `config.go`.

Done when: staff/guest get AuthFailed on admin routes; values survive save/load; old GOB file loads.
