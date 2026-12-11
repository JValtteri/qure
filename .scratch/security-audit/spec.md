# Security Audit Fixes Spec

## Goal

Fix a selected set of findings from the OWASP Top 10:2025 security audit of commit `6a9443f` (the audit report is kept locally and is not in the repository). Each ticket names the finding IDs it closes.

## In scope

| Finding | Ticket | Decision |
|---|---|---|
| F-01 | 01 | Fix as recommended |
| F-02 | 01 | Fix as recommended (one fix with F-01) |
| F-04 | 02 | Reject new reservations on draft events unless the caller is staff. Event IDs are **not** changed. |
| F-05 | 03 | Server issues the session cookie (`HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=…`), and the key leaves response bodies. `Secure` can be turned off only for local development. **No idle timeout.** |
| F-06 | 04 | By default, an anonymous booking's password stays its reservation ID. After the reservation is completed, the booker is offered a dialog to set their own password. |
| F-07 | 05, 06 | Fix as recommended. Email confirmation is out of scope until mail delivery exists. |
| F-10 | 07 | Fix as recommended |
| F-12 | 08 | Fix as recommended |
| (follow-up) | 09 | Tell a throttled user when to try again |
| (follow-up) | 10 | Documentation: HTTPS is required (reverse proxy or built-in TLS). No code change. |
| F-07 follow-up | 11 | Trusted-device cookie so returning users are never locked out; shorter maximum login back-off (5 min) |
| F-03 | 12 | Fix as recommended: trusted-proxy client IP resolution |
| F-16 (part) | 13 | Session cookie named `__Host-sessionKey`, with a plain-name fallback for local development |

## Out of scope

Every other audit finding (F-08, F-09, F-11, F-13 to F-15, the rest of F-16, F-17 to F-21), and the parts of F-04 and F-06 not listed above. That means random event IDs, and hiding reservation IDs from staff views.

## Sequencing

The maintainer wants a linear history with rebases only. The tickets form a single chain (01 → 02 → … → 13), so no two tickets that touch the same code are in flight at once. Start each ticket's branch from the previous ticket's merged result.

## Tests

Every fix comes with a regression test that fails before the fix. Client tests that involve times follow the timezone rule in `AGENTS.md`.
