# 02: Refresh the reservation list after deleting a reservation

**What to build:** A successful reservation delete removes the row from the reservation list immediately and keeps it gone without a browser refresh.

**Blocked by:** None.

**Status:** resolved

Type: task

- [x] `cancelReservationHandler` in `client/src/components/UserForm/UserForm.tsx:138-152` removes the cancelled reservation from `reservations` on success and then refetches the authoritative list.
- [x] A failed cancel leaves the list unchanged and surfaces the error as it does today.
- [x] The same explicit refresh pattern is applied to `amendReservationHandler` (`UserForm.tsx:117-136`), which has the same stale-list problem.
- [x] `showPopup` is removed from the data-refresh effect at `UserForm.tsx:53-55`; popup state no longer controls data loading.
- [x] The `loadingEvents` drop guard in `updateReservations` (`UserForm.tsx:337-357`) is replaced by request sequencing: a new refetch is never dropped, and an older response cannot overwrite a newer one.
- [x] Reservation cancel/amend toggles `requestedUpdate` so event slot counts in `EventList` refresh too.
- [x] A regression test deletes a reservation while another list request is pending and asserts the deleted reservation is absent afterwards.

## Comments

The server already deletes the record when `Size == 0` (`server/internal/state/reservations.go:101-140`) and rebuilds `/api/user/list` from live records. A refresh fixes the UI because it remounts `UserForm` and reruns the load effect.

Today the only refetch after delete is indirect: `setShowPopup(true)` changes an effect dependency (`UserForm.tsx:53-55`). That refetch is silently dropped if a list request is already in flight (`UserForm.tsx:341-343`), and a pre-delete response can still arrive afterwards and overwrite fresh data. `ReservationsList.tsx:68-71` starts a fetch when a card is clicked, so this race is easy to hit in normal use.

`ReservationsList.tsx:37` also sorts the state array in place. Sort a copy while touching this flow.

- Merged `client-fixes/02-reservations` into `client-frontend-fixes-integration`. `UserForm` now removes a cancelled reservation optimistically on success, refetches explicitly, applies the same explicit refresh/requestedUpdate pattern to amend, decouples loading from `showPopup`, and replaces the shared drop guard with request sequencing. `ReservationsList` sorts a copy instead of mutating state. Added a regression test for delete+refresh behavior. Verification: `cd client && npm test -- --runInBand` passed in the ticket worktree and on integration after merges; `npm run lint` still fails due pre-existing baseline errors; `npm run build` pending final integration verification.
