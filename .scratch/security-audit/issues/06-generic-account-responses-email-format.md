# 06: Generic responses for register, reserve and delete; email format check (F-07, part 2)

**What to build:** The API no longer says whether an email is registered, and the server checks email format.

Today, register and anonymous reserve return an "email taken" error, and account deletion reports "User '…' not found". After this ticket:

- Register with a taken email returns a generic failure that doesn't confirm the account exists. The client shows a neutral message such as "Couldn't create the account. If you already have an account, log in instead."
- An anonymous reservation with an email that already has an account returns a generic failure. The client shows a neutral message that suggests logging in if they already have an account.
- Account deletion failures return a generic error that doesn't echo or confirm the user.
- The server validates email format (a practical check, not full RFC 5322) on register, anonymous reserve and login, and returns the existing field-error shape for the `User` field. The client marks the field as it does for other validation errors.

Email confirmation is out of scope until mail delivery exists.

**Blocked by:** 05 (auth code changed in 05, reservation dialog in 04; kept sequential for a linear history).

**Status:** resolved

- [x] Register with an existing email and register failing for another reason are indistinguishable in response code and body.
- [x] An anonymous reserve with an existing account's email does not return an error that confirms the account exists.
- [x] Deletion errors do not include the user name or say whether it exists.
- [x] Malformed emails are rejected with a field error on `User` for register, anonymous reserve and login. Valid emails, including plus-addressing and subdomains, are accepted.
- [x] The client shows the neutral messages in every supported translation, and no client text says the email is taken.
- [x] Server and client tests cover the above.

## Comments

- Resolved on `sa-06`: register failures share `registration_failed`, anonymous temp-client failures share `reservation_failed`, user deletion failures are all `auth_failed` and admin delete of an unknown user is `delete_failed`; register, anonymous reserve and login reject malformed emails with `User: "invalid email"` (login exempts the first-admin name `admin`); the client shows neutral en/fi/sv messages.
