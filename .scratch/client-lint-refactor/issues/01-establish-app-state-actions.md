# 01: Establish app state actions and a test reset seam

**What to build:** No user-visible change. Every app-wide state write has one
named owner, and tests can start from clean state without leaking globals
between cases.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] Named actions exist for app-wide view, auth, and refresh state.
- [ ] A reset seam lets tests restore initial app state between cases.
- [ ] Existing tests and build pass with no behavior change.
- [ ] No component writes app-wide signal state directly yet.

## Answer

Implemented on integration branch `client-lint-refactor-integration` (tickets 01-08 merged; lint/test/build green). See commits d479d47/d87034c range from a3a9cd3.

## Comments

This is the prefactor/expand step. Existing components and helpers keep working
against the old shape while the new action API is introduced beside it, so the
migration batches can land independently.
