# 02: Detail-only controls use array-index membership

**Suspected bug:** Detail-specific controls are hidden using an array-index
membership check (`view in ["editor", "inspect"]`) rather than a contains check.
For a string view value this is likely always false, so the controls may remain
visible in editor and inspect views.

**Status:** needs-review

Type: bug

Ticket: none (documentation only)

- [ ] Reproduce by opening an event and switching to editor and inspect views.
- [ ] Confirm the intended hide condition.
- [ ] Replace the check with explicit membership if the intent is to hide those controls.
- [ ] Add a regression test for view-dependent control visibility.
- [ ] Decide whether this belongs in client-lint-refactor ticket 03.

## Comments

Found while reading the event-detail view during the lint investigation. This
is a behavior bug, not one of the lint findings.
