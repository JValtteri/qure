# 01: Amend and cancel act only on the caller's own reservation (F-01, F-02)

**What to build:** A logged-in user can amend or cancel only their own reservation. Today any session that knows a reservation ID can resize the reservation, take it over (the caller becomes its owner) or cancel it. The amend also trusts the event and timeslot that the client sends. So a user can "amend" their reservation into a different event, which overwrites that event's timeslot with the original timeslot's capacity, reservation list and queue.

After this ticket, the user amend and cancel paths work like the admin path already does. Under the lock, they load the stored reservation, require that its owner is the session's client, and build the amend or cancel from the stored reservation's event and timeslot, not from request fields. If a request names a different event or timeslot than the stored reservation, it is rejected. The session is authenticated before the reservation ID is looked up, and an unknown ID gets the same generic error as a reservation the caller doesn't own. That way the response doesn't reveal whether an ID exists.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] User B cannot amend user A's reservation: the request fails, and A's reservation (owner, size, event, timeslot) and both users' reservation lists are unchanged.
- [x] User B cannot cancel user A's reservation: the request fails, and A's reservation still exists and is still in A's list.
- [x] Amending a reservation with an event ID or timeslot that differs from the stored reservation is rejected. No event's timeslot (size, reservation list, queue) changes.
- [x] An unknown reservation ID and a reservation owned by someone else return the same error code and message.
- [x] An unauthenticated amend or cancel fails on the session check, whether or not the reservation ID exists.
- [x] The owner's own amend and cancel still work, including for temporary (anonymous) accounts.
- [x] The client still amends and cancels the user's own reservations correctly. If the client sends the event and timeslot, they must match the stored values.
- [x] Regression tests for all of the above, in the state package and through the HTTP handlers. They pass with `-race`.

## Comments

- Resolved: user amend/cancel now authenticate first, then build the change from the caller-owned stored reservation (unknown and foreign IDs share one `reservation_not_found` error; mismatched event/timeslot gets `reservation_failed`); state, HTTP and client regression tests added.
