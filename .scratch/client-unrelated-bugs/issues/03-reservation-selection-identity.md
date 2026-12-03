# 03: Reservation selection mixes event and reservation identities

**Suspected bug:** The selection signal is described as holding a reservation
ID, but the list writes an event ID and the detail card passes reservation IDs
back to edit and cancel handlers. With several reservations for one event, a
selection may resolve to the wrong reservation or reset the card at the wrong
time.

**Status:** needs-review

Type: bug

Ticket: none (documentation only)

- [ ] Determine the canonical identity for the selected reservation.
- [ ] Reproduce with multiple reservations for the same event.
- [ ] Make selection, lookup, edit, cancel, and draft-reset keys use that identity.
- [ ] Add a regression test for selecting one of several reservations.
- [ ] Decide whether this belongs in client-lint-refactor ticket 05.

## Comments

Found while mapping selection and keyed-remount behavior. The current helper
matches reservations by event ID, while the card callbacks pass reservation ID.
This matters more once the card is keyed by identity.
