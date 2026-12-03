# 03: Migrate event navigation and detail loading to state actions

**What to build:** A user can open an event, move between detail and editor
views, close a view, and see refreshed event details after a change.

**Blocked by:** 01.

**Status:** ready-for-agent

- [ ] Event selection, view changes, and view closing use named actions.
- [ ] The selected event ID is derived instead of mirrored into local state.
- [ ] Detail loading uses a stable, generation-guarded loader.
- [ ] Dependency lists are complete without causing refetch loops.
- [ ] Tests cover opening, switching views, closing, and refresh.
