# 08: Password change only for the session's own account (F-12)

**What to build:** A logged-in user can change only their own password. Today, the password change looks up the target account from the request's user field, checks that *some* session is valid, and checks the target's current password. It never checks that the session belongs to the target account. After this ticket, the change is rejected unless the authenticated session's client is the target account, as account deletion already requires. The rejection uses the same generic authentication error as a wrong password.

**Blocked by:** 07 (session code changed in 07; kept sequential for a linear history).

**Status:** resolved

- [x] User B, logged in, cannot change user A's password even with A's correct current password. A's password and sessions are unchanged.
- [x] A user can still change their own password, and sessions rotate as before.
- [x] The anonymous booker's set-password flow from ticket 04 still works.
- [x] Regression test in the state package and through the HTTP handler.

## Comments

- Resolved on sa-08: `state.ChangePasswordAndRotate` now rejects with `ErrAuthentication` (generic `auth_failed`) unless the session's client is the target account; the check runs before the password compare, after the busy check.
