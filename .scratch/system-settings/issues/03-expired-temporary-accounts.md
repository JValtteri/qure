# 03: Removal of expired temporary accounts

**What to build:** On each cleanup pass, temporary (guest) accounts past their expiry that hold no remaining reservations are removed, with their sessions. Normal, staff and admin accounts are never removed by expiry.

**Blocked by:** 02 (Retention setting and removal of expired reservations and events)

**Status:** ready-for-agent

- [ ] An expired temporary account with no reservations is removed and can no longer log in; its email is free to book again
- [ ] An expired temporary account that still holds an unexpired reservation is kept
- [ ] Non-temporary accounts are untouched regardless of their expiry value
- [ ] Removal goes through the full account cleanup path (sessions, staff sign-ups, indexes)
