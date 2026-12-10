# 04: Anonymous booker can set their own password (F-06)

**What to build:** By default, an anonymous reservation's temporary account still uses the reservation ID as its password. That doesn't change. What's new: once the anonymous reservation has been **completed and registered**, the client opens a dialog that:

- shows the booker their reservation ID,
- explains that if they don't set a password, their reservation ID will be their password for logging in to view, change or cancel the booking,
- lets them enter a new password twice, or skip.

Use the same or a similar dialog to the one an admin uses to change a user's password (reuse or generalise that component). Setting a password goes through the existing user password-change flow, with the reservation ID as the current password. After ticket 03, that flow rotates the session and reissues the cookie. Skipping leaves the reservation ID as the password.

Today, amending a temporary account's reservation resets the account password to the reservation ID. That must change: the reservation ID becomes the password only when the temporary account is created, so a password the booker chose is never overwritten by a later amend.

**Blocked by:** 03 (the password change relies on the server-issued cookie; kept sequential for a linear history).

**Status:** resolved

- [x] After a successful anonymous reservation, the set-password dialog opens and shows the reservation ID, with text saying the reservation ID is the password if none is set.
- [x] The dialog is not shown for failed reservations, for logged-in (non-temporary) users, or after an amend.
- [x] Entering matching passwords sets the temporary account's password. The booker can then log in with the email and the new password, and the reservation ID no longer works as the password.
- [x] Skipping leaves the reservation ID as the password, and logging in with it works.
- [x] Password length rules and field-error marking match the existing password dialogs. Mismatched passwords are caught before sending.
- [x] Amending the reservation after setting a password does not reset the password to the reservation ID.
- [x] Dialog text is added to every supported translation.
- [x] Server tests cover the change with the reservation ID as the current password and the "amend doesn't reset password" rule. Client tests cover show, set and skip.

## Comments

- Resolved: after an anonymous booking's confirmation is dismissed, `BookerPasswordDialog` (built on the generalised `NewPasswordDialog`, formerly `AdminPasswordDialog`) offers a password via `/api/user/change` with the reservation ID as the current password; the server now sets the reservation-ID password only when it creates the temporary account, so neither an amend nor a later booking in the same session overwrites a chosen password.
