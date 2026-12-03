# 06: Fix admin inspection and user-list flows end-to-end

**What to build:** An admin can inspect event reservations and the user list,
filter and sort the tables, open a user card, change a role, and delete a user;
the lists reload when the relevant view or dialog changes.

**Blocked by:** 01.

**Status:** ready-for-agent

- [ ] Reservation and user lists use stable, generation-guarded loaders.
- [ ] View and dialog state changes that genuinely require a reload trigger one.
- [ ] Table filtering and sorting react to changes in their inputs.
- [ ] The role draft resets only when the selected user identity changes.
- [ ] Tests cover admin reloads and role change.
