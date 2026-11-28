# 01: Freeze startup config and use its hash settings

**What to build:** After the server starts, settings stay fixed. New passwords are hashed with the settings from loaded config. Passwords saved before this change still verify.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] Config values cannot change after startup load.
- [ ] New hashes use the loaded hash settings instead of compile-time defaults.
- [ ] Saved hashes created with older settings still verify.
- [ ] Existing config, crypt and server tests pass.
