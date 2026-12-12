# 02: Retention setting and removal of expired reservations and events

**What to build:** The admin sets a retention time in System settings. A background cleanup task, run at startup and then periodically, removes reservations whose timeslot started more than the retention time ago and events that ended more than the retention time ago (end = the later of the event end and its last timeslot), then saves state. Reservation expiry is computed from the current setting, so changing it affects existing reservations, and the expiry shown to users follows it.

**Blocked by:** 01 (System settings tab with configurable timeslot increment)

**Status:** ready-for-agent

- [ ] Retention is editable in System settings (entered in hours/days), seeded from the existing reservation overtime value
- [ ] Expired reservations are removed through the normal removal path, so event timeslots, client and email indexes stay consistent
- [ ] Expired events are removed together with their reservations
- [ ] An event still running (multi-day) is never removed
- [ ] Boundary covered: an entry exactly at its expiry time
- [ ] The cleanup pass holds the state locks once, logs counts (no emails), and saves only when it removed something
- [ ] The cleanup interval is a startup config value, documented in the example config
- [ ] Race-detector test with reservations made while cleanup runs
