# 01: System settings tab with configurable timeslot increment

**What to build:** A full administrator opens Admin tools → System settings, changes the timeslot increment and saves. New timeslots added in the event editor then default to that gap after the previous slot. This builds the runtime settings foundation the other settings tickets extend: a settings record held in state and persisted with the rest of the database, seeded from config defaults on first boot, an admin read/update endpoint and a public read endpoint. Includes the ADR that narrows the "no runtime config reload" rule: deployment config stays frozen, operational settings become runtime state.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] The System settings tab is shown only to users with the `admin` role; staff and guests never see it
- [ ] Admin settings endpoints reject staff, guests and anonymous callers
- [ ] The increment is validated (sensible range) on the server with field errors highlighted in the UI
- [ ] The event editor uses the configured increment and falls back to 20 minutes while settings load or on error
- [ ] A saved value survives a server restart; a database file saved before settings existed loads with defaults
- [ ] ADR recorded and the config comment updated to match
- [ ] Translations for en/fi/sv
- [ ] Client tests involving times pass under `TZ=UTC` and `TZ=America/Los_Angeles`
