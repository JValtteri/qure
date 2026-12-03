# 02: Migrate login, logout, and session resume to state actions

**What to build:** A user can log in, log out, cancel login, and resume a saved
session normally; the login dialog opens and closes at the right times; the
event list still refreshes when the signed-in identity changes.

**Blocked by:** 01.

**Status:** ready-for-agent

- [ ] Login success, logout, cancel, and session resume use named state actions.
- [ ] Auth identity changes still trigger an event-list refresh.
- [ ] Loose catch types in this flow are replaced with `unknown` narrowing.
- [ ] Suppressions for deliberate signal writes are removed from this flow.
- [ ] Tests cover login, logout, and clean-state isolation.
