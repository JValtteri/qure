# 06: Turn a temporary account into a normal account

**What to build:** A user logged into a temporary (guest) account sees in the user menu a line stating that the account is temporary and when it expires, and a **Make permanent account** button. Clicking it turns the account into a normal account whose expiry follows the rules for newly registered accounts (never expires).

A password change is required **only while the account still has its automatically generated password** (the reservation ID set at anonymous booking). If the user has already chosen their own password (e.g. through the booker password dialog or a password change), the conversion is a single confirmation with no password change. The server tracks whether the password is still the generated one; accounts loaded from older database files are treated as still having the generated password.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] The session/login reply tells the client whether the account is temporary, when it expires, and whether it still has a generated password
- [ ] Temporary users see the expiry line (localised date) and the button; normal users see neither
- [ ] With a generated password: the user must set a new password meeting the minimum length; conversion and password change happen in one transaction
- [ ] With a self-chosen password: conversion needs only confirmation, and the password is unchanged
- [ ] Any password change or admin password reset marks the password as no longer generated
- [ ] After conversion the account is no longer temporary and never expires; the UI updates without re-login
- [ ] Conversion of a non-temporary account is refused; a stale or mismatched session cannot convert another account (ownership tests like the existing password-change ones)
- [ ] Translations for en/fi/sv; client tests pass under `TZ=UTC` and `TZ=America/Los_Angeles`
