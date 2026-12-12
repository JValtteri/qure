# 09 Client: "Modify reservation" flow

Status: open
Blocked by: 08

See spec § Modify reservation.

- `DetailCard`: load own reservations for the event (refresh on `requestedUpdate` and auth change); button label "Modify reservation".
- `ReservationForm`: `mode` prop, pre-select + pre-fill size, confirm label "Confirm changes", call `amendReservation` with chosen timeslot; success/partial popups worded for modification.
- `TimeslotList`/`ListCard`: "your reservation" highlight class distinct from selection.
- Translations en/fi/sv.

Done when: jest tests for label switch, preselection, highlight, amend request payload, multi-reservation case; timezone-safe.
