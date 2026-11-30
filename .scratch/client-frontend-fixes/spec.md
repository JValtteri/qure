# Client frontend bug fixes

Status: ready-for-agent

## Problem Statement

Three client-side bugs make the UI disagree with server state.

1. Account creation checkboxes are not usable by iOS/Safari users. `index.css:164-174` applies the app's text-input styling to every `input`, including native checkboxes. WebKit paints those controls differently from Chrome/Firefox. `PolicyAccept.tsx:18-20` also points its label at a nonexistent input id and puts block content inside the label.

2. Deleting a reservation leaves the deleted row in the list until a full refresh. `UserForm.cancelReservationHandler` (`UserForm.tsx:138-152`) never updates `reservations` or triggers a refetch directly. Refresh is coupled indirectly to `showPopup` (`UserForm.tsx:53-55`), and `updateReservations` silently drops a refetch when another request is in flight (`UserForm.tsx:341-343`).

3. Logging out leaves draft events on the event list. `App.tsx:34-40` keeps the event list in local React state and refetches only when `requestedUpdate` changes. Logout changes `user` and `show` (`TitleBar.tsx:29-38`) but not `requestedUpdate`, so the admin-authorized snapshot survives. The same stale-snapshot problem exists after login, registration, session resume and self-delete.

The backend is already correct: cancel deletes the record, and a fresh `/api/events` request hides drafts from non-staff users. No server changes are needed.

## Solution

Normalize the native checkbox appearance instead of replacing it with a custom control. Scope the global text-input rules away from checkboxes/radios, give checkboxes explicit size and color behavior, and repair the policy checkbox markup so tapping the label works on touch devices.

Make reservation mutations own their state updates: remove the deleted row immediately on success, refetch explicitly, decouple data refresh from popup state, and replace drop-on-in-flight guards with request sequencing where the newest request always wins.

Make auth state own event-list visibility: derive visible events from the current role on every render, refetch when auth identity/role changes, and clear the privileged snapshot on logout. Keep `requestedUpdate` for event/reservation content changes.

## Decisions

- Keep native checkboxes. Exclude `input[type="checkbox"]` and `input[type="radio"]` from the global text-input rule in `index.css:164-174`; add explicit checkbox sizing, tap target, `accent-color` and a predictable `color-scheme` so WebKit renders checked state reliably.
- Give the policy checkbox a real `id="gdpr-accept"` matching its label's `htmlFor`, and use an id on the grid container rather than putting `PrivacyPolicy`'s block content inside the `<label>`.
- Do not add Safari user-agent detection. Fix the CSS and markup so all browsers get a valid, predictable control.
- In `UserForm`, remove `showPopup` from the data-refresh effect. After a successful cancel or amend, update `reservations` from the mutation result and call `updateReservationsHandler()` explicitly.
- Replace the shared `loadingEvents` drop guard in `UserForm.tsx:24,341-355` with a per-loader generation counter. A new request is never dropped; only the newest response may call `setReservations`.
- Toggle `requestedUpdate` after reservation cancel/amend so event slot counts in `EventList` are refreshed too.
- In `App`, derive `visibleEvents` from `events` and `user.value.role`: drafts are visible only to `staff` and `admin`. Pass `visibleEvents` to `EventList`. Sort a copy in `EventList.tsx:27` instead of mutating React state.
- Refetch events when `requestedUpdate` changes and when `loggedIn`, `username` or `role` changes. This covers `resumeSession`, login, registration, logout and self-delete without adding callbacks at every call site.
- Clear the privileged event snapshot when auth identity/role changes, and filter drafts during render as defense in depth so no draft flashes after logout even before the refetch resolves.
- Use the same generation-counter pattern in `App.updateEvents` (`App.tsx:78-96`) so a slow pre-logout response cannot restore drafts after logout.
- Await `logout()` in `TitleBar.handleLogout`; clear the cookie and local auth state only after the server logout succeeds, and report failures instead of silently ending the session locally.
- Add component-level regression tests using React Testing Library and jsdom. The current Jest config only runs node-based helper tests (`jest.config.js:7-8`) and cannot catch any of these bugs.

## Verification

- `cd client && npm test` with new tests for checkbox markup, reservation delete refresh, and auth-driven event refresh.
- `cd client && npm run lint && npm run build`.
- Manual check on real iOS Safari: open the login dialog, tick "New account", confirm both the new-account and policy checkboxes are visible and toggle by tap, then register.
- Manual desktop check in Chrome/Firefox for checkbox appearance and unchanged login/registration layout.
- Manual flow: create two reservations, delete one, confirm it disappears without refresh; log in as admin, confirm a draft event appears, log out, confirm the draft disappears without refresh.
