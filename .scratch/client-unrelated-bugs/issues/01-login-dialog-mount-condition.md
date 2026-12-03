# 01: Login dialog mount condition tests the signal object

**Suspected bug:** The login dialog is mounted unconditionally because the
condition tests the signal object itself rather than its value. The dialog
currently hides itself through a prop, so there may be no visible breakage,
but opening and closing no longer control mounting.

**Status:** needs-review

Type: bug

Ticket: none (documentation only)

- [ ] Confirm whether the dialog should stay mounted for password-manager
      behavior or mount only while login is requested.
- [ ] If mount-on-demand is correct, gate it on the signal value or a named
      state action.
- [ ] Verify login, cancel, logout, and session resume after the change.
- [ ] Decide whether this belongs in client-lint-refactor ticket 02.

## Comments

Found while mapping app-wide signal state. In the current App component the
conditional uses the signal object, which is always truthy, rather than its
`.value`. The Login component still receives a hidden flag, so the symptom is
persistent mounted form state rather than an always-visible dialog.
