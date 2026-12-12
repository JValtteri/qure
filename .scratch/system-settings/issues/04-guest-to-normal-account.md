# 04 Convert temporary account to normal account

Status: open
Blocked by: none

See spec § Guest → normal account.

- `Authentication` + client `AuthState`: `IsTemporary`, `ExpiresDt`.
- `state.ConvertTemporaryClient(credentials, newPassword)`; errors for non-temp client, bad password, short password, busy hash.
- Route `POST /api/user/convert`; validation of `NewPassword` length.
- UI in UserForm "Edit account": info line with expiry date (localized formatting) + "Make permanent account" button → password dialog → on success re-authenticate.

Done when: Go tests for ownership/stale-session races like `password_change_ownership_test.go`; jest tests timezone-safe (AGENTS.md).
