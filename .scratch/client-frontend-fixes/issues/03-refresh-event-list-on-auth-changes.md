# 03: Refresh the event list when auth state changes

**What to build:** Draft events disappear as soon as an admin logs out, and the event list always matches the current user's authority without a page refresh.

**Blocked by:** None.

**Status:** resolved

Type: task

- [x] `App` derives the events passed to `EventList` from `events` and `user.value.role`; drafts are visible only to `staff` and `admin` on every render.
- [x] `App.tsx:38-40` refetches events when `loggedIn`, `username` or `role` changes as well as when `requestedUpdate` changes. This covers login, registration, session resume, logout and self-delete.
- [x] The privileged event snapshot is cleared on auth identity/role change, and draft filtering during render prevents any flash of draft content after logout.
- [x] `App.updateEvents` (`App.tsx:78-96`) uses request sequencing so an in-flight pre-logout response cannot restore drafts after logout.
- [x] `TitleBar.handleLogout` (`TitleBar.tsx:29-38`) awaits `logout()` and only clears the cookie and local auth state after server logout succeeds; failures are reported instead of silently ending the session locally.
- [x] `EventList.tsx:27` sorts a copy of `items` instead of mutating React state.
- [x] A component test covers admin login seeing a draft, then logout hiding it immediately and triggering a fresh fetch; a second test covers session resume or login revealing drafts after a guest fetch.

## Comments

`App.tsx:34` stores the event list in React state. Its only refetch trigger is `requestedUpdate.value` (`App.tsx:38-40`). Logout in `TitleBar.tsx:29-38` updates `user` and `show` but not `requestedUpdate`, so the admin-authorized array — including drafts — stays in memory. `EventList.tsx:28-32` renders every item and never checks `Draft`.

The backend filters drafts on a fresh request (`server/internal/state/events.go:24-32`) using staff status, so both `staff` and `admin` roles may see drafts. After the client clears the session cookie and the server removes the session, a new `/api/events` response excludes drafts.

Auth transitions that currently leave the event snapshot stale: `resumeSession` (`components/common/utils.ts:30-48`), `Login.submit` (`Login.tsx:35-50`), `Login.signUp` (`Login.tsx:52-78`), `TitleBar.handleLogout`, and account self-delete (`UserForm.tsx:80-101`). Keying the effect on auth fields covers all of them without threading callbacks through each component.

- Merged `client-fixes/03-events-auth` into `client-frontend-fixes-integration`. App now derives visible events by role, clears privileged snapshots and refetches on auth identity/role changes with request sequencing, EventList sorts a copy, and TitleBar awaits server logout before clearing local state. Added component tests for logout hiding drafts and login revealing drafts after a guest fetch. Verification: `cd client && npm test -- --runInBand` passed in the ticket worktree and pending final integration verification; `npm run lint` still fails due pre-existing baseline errors; `npm run build` pending final integration verification.
