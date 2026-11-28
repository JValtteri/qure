# Thread safety for server state

Status: ready-for-agent

## Problem Statement

The backend holds clients, sessions, events and reservations in memory. Many HTTP handlers can run at the same time. The current lock rules are not consistent. Some code uses locks, some code does not, and some code uses a different lock for the same value.

Two faults are proven by the race detector. The rate limiter watchdog reads a blocked-request count while `Allow` writes that count with a different lock. `Save` adds to a wait group while shutdown waits on that group. Other unsafe paths exist: removing a client, checking for an admin, reading or clearing sessions, reading reservation lists, and saving the GOB file.

The result can be wrong data, lost updates, a torn GOB file, a panic from concurrent map access, or two requests waiting for each other forever. The project has an open checklist item that asks for one consistent strategy for when and where locks are used.

## Solution

Give `state` one clear job as the only thread-safe entry point for shared data. `state` owns the locks. `model` holds data only. Exported `state` functions take the locks and return copies. Internal helpers take no locks and state their precondition in their names. All code that needs shared data goes through this boundary.

Use per-collection locks, not one lock for all state. Take locks in one fixed order: event, then reservation, then client. This keeps the change focused and stops deadlocks.

Save state by gob-encoding into a memory buffer while the locks are held, then writing that buffer to a temporary file and renaming it over the GOB file. A second concurrent save does nothing and returns at once. Keep the current save call shape.

Make the rate-limit hit count atomic, freeze config after startup, and build hash parameters after config load. Add a separate CI race job so these faults cannot return.

## User Stories

1. As a reservation user, I want two registration requests with the same email to produce one client, so that accounts cannot duplicate under concurrent load.
2. As a reservation user, I want my session to resume while another request culls expired sessions, so that a valid session is not removed by a race.
3. As a reservation user, I want to create and amend reservations concurrently without duplicate IDs, so that each reservation has one canonical record.
4. As a reservation user, I want two reservations on the same timeslot to be counted correctly, so that capacity and queue stay correct.
5. As a reservation user, I want cancel and amend on the same reservation to give one final result, so that my booking state is predictable.
6. As a guest user, I want an anonymous reservation to create a temporary client safely, so that my reservation works during peak traffic.
7. As a guest user, I want the session key from a reservation reply to be valid at once, so that I can log in immediately.
8. As a registered user, I want password change to replace all old sessions atomically, so that stolen sessions stop working.
9. As a registered user, I want password change to keep my new session valid, so that I do not have to log in twice.
10. As a user, I want my reservation list to be a copy, so that it cannot change while I read it.
11. As a user, I want delete account to remove all indexes, so that my email and sessions cannot be found after deletion.
12. As a user, I want role changes to be visible consistently, so that admin checks do not see mixed values.
13. As a staff member, I want event lists to be safe while users reserve, so that displayed capacity is stable during response encoding.
14. As an admin, I want to edit an event while reservations are made, so that neither request loses updates.
15. As an admin, I want to delete an event safely, so that no reservation points to a removed event.
16. As an admin, I want to list all users without seeing races on role or email, so that audit output is correct.
17. As an admin, I want to list a user's reservations while that user amends them, so that I see one consistent set.
18. As an admin, I want GDPR log lines to name the right user, so that access records stay trustworthy.
19. As an operator, I want state saved while requests run to produce a consistent GOB file, so that restart state is not torn.
20. As an operator, I want a second concurrent save to do nothing, so that duplicate writes do not fight over the file.
21. As an operator, I want the GOB file written through a temporary file and rename, so that a crash cannot leave a half-written DB file.
22. As an operator, I want `saveload` to remain swappable, so that a later database backend can replace GOB storage.
23. As an operator, I want startup loading to install state under a lock, so that no request sees half-loaded indexes.
24. As an operator, I want config to be frozen after startup, so that handlers never read changing settings.
25. As an operator, I want hash parameters built after config load, so that configured hash values are used for new hashes.
26. As an operator, I want old saved hashes to keep working, so that config changes do not lock out users.
27. As a client of the rate limiter, I want blocked-request counts read safely, so that abuse logs are correct.
28. As a client of the rate limiter, I want existing rate-limit logs to keep the offending IP, so that the security notes stay satisfied.
29. As a developer, I want locks owned by `state`, so that no other package can take them by accident.
30. As a developer, I want `model` to be data-only, so that lock policy has one owner.
31. As a developer, I want exported `state` functions to lock themselves, so that callers have a clear safe entry point.
32. As a developer, I want internal helpers named with `Locked`, so that their precondition is visible at the call site.
33. As a developer, I want one lock order, so that two requests cannot wait for each other forever.
34. As a developer, I want no raw lock methods on collections, so that callers cannot bypass the boundary.
35. As a developer, I want uniqueness checks inside locked inserts, so that check-then-insert races disappear.
36. As a developer, I want composite operations to hold a lock once, so that I do not copy the same data twice or see intermediate state.
37. As a developer, I want reservation replies to use a small view, so that timeslot maps are not copied when not needed.
38. As a developer, I want client and event clones to copy mutable parts only, so that safety costs stay low.
39. As a developer, I want mutators to take IDs, so that no caller can mutate live state through a stale pointer.
40. As a reviewer, I want `go test -race` in CI, so that new races fail the pull request.
41. As a reviewer, I want a separate fast coverage job, so that normal feedback stays quick.
42. As a reviewer, I want concurrency tests at the HTTP seam, so that they test behavior instead of lock internals.
43. As a reviewer, I want existing limiter tests to run under `-race`, so that watchdog-versus-allow stays covered.
44. As a reviewer, I want no new view type set beyond reservation replies, so that change size stays controlled.
45. As a maintainer, I want this decision record in the issue tracker, so that implementation can proceed without relitigating choices.

## Implementation Decisions

- Use route B. Keep per-collection locks, but give them one owner and one rule set.
- `state` owns three private locks: one for clients, one for events, one for reservations. No other package sees these locks.
- `model` becomes a data-only layer. Remove package-level locks and raw lock methods from it.
- Exported `state` functions acquire the needed locks and are the thread-safe entry points.
- Unexported helpers that require a held lock use a `...Locked` name. They are called only from `state`.
- Every path that takes more than one lock uses this order: event, then reservation, then client.
- No exported `state` function returns a live client, reservation or event. Callers receive copies.
- Internal locked helpers work on live data. Do not copy live data into an internal object and then copy that object into a reply.
- Add `Clone()` to `Client` and `Event`. Copy scalar fields directly. Copy mutable maps and slices into new containers.
- Add one small `ReservationView` for reservation replies. It carries the small event fields that middleware uses. Do not copy timeslot maps for reservation replies.
- Keep `model.Reservation` for internal locked work.
- Change state mutators to take IDs instead of pointers. Update authentication and admin middleware to pass IDs.
- Make these composite operations single locked transactions: new client plus initial session, reservation create/amend/cancel, session resume plus expiry culling, password change plus session rotation.
- Move uniqueness checks and ID generation into locked insert helpers. Remove the generic uniqueness helper that locks the wrong collection.
- Replace direct session clearing with a state operation that updates the client's sessions and the session index in the same critical section.
- `Save` takes all three locks in order and gob-encodes into a memory buffer. It releases the locks before disk write.
- `saveload.EncodeGob` is not thread-safe. It is only valid while `state` holds the locks. It receives no locks of its own.
- `Save` writes the buffer to a temporary file, then renames the temporary file over the GOB file.
- Keep `Save(filename)` with no return value. When a save is already running, a second call returns at once and does nothing.
- Startup loading installs state under the write lock and rebuilds indexes under the same lock. Loading and reset helpers are startup or test operations, not request operations.
- `limiterHits` becomes `atomic.Uint64`. `Allow` increments it. The watchdog reads it. Keep the existing IP abuse log.
- `config.CONFIG` is read-only after `LoadConfig`. Do not add runtime config reload in this change.
- Add explicit hash-parameter initialization after config load. Saved hashes keep their own parameters, so this affects new hashes only.
- CI keeps the current fast coverage job and adds a separate race job that runs the full backend suite with `-race`.
- No client-side API shape changes are needed. The client already reads timeslots from event replies.

## Testing Decisions

A good test drives external behavior through the public seam and checks the result. It does not assert which lock was used. It does not touch internal maps except for clearly marked setup helpers. It uses a temporary GOB file and cleans it up.

Primary seam: HTTP request handling through `httptest`, with multiple requests running at the same time. This seam covers handlers, middleware, `state`, and the rate limiter together.

Support seam: `state.Save` and `Load` called with a temporary GOB file while HTTP requests run. This is the highest seam that can reach persistence, because shutdown is the normal save trigger.

Existing seam to reuse: rate-limiter middleware tests that run the watchdog and `Allow` at the same time. They must run under `-race` in the new CI race job.

Modules to test:

- `state`: duplicate registration, reservation create/amend/cancel on the same timeslot, session churn, password change with session rotation, save while requests run, duplicate saves.
- `server`: concurrent HTTP requests for login, reserve, cancel, event read, admin event edit, and user lists.
- `ratelimiter`: watchdog-versus-allow under the race detector, with IP abuse log preserved.
- `saveload`: GOB file written through a temporary file and renamed; reload sees one consistent set.
- `crypt`: hash parameters come from loaded config and old saved hashes still verify.

Prior art to reuse:

- Existing state save/load tests already use a temporary GOB file.
- Existing reservation tests already cover register, amend and cancel flows.
- Existing limiter tests already run the watchdog against `Allow`.
- Existing handler tests already build requests against the mux.

## Out of Scope

- Route A, where one lock protects all state.
- A full set of view types. Only `ReservationView` is added now.
- Runtime config reload or a config mutex.
- Write-through or incremental persistence.
- Replacing the GOB store with a database.
- Client-side API changes.
- Copy-on-write state.
- The open security notes about unhashed session keys in searchable indexes, unlimited sessions and unlimited users, except where changes are needed for lock safety.
- Database culling, DB encryption, or moving the password to an environment variable.
- Changing saved password hashes that were created with older settings.

## Further Notes

The source checklist item asks for thread-safe access to common data and one consistent strategy for lock level. This spec records that strategy.

The storage note says `saveload` must stay easy to swap. The in-memory-buffer route keeps encoding in `saveload`, but makes the lock precondition explicit on the `state` caller.

The security notes require rate-limit abuse logs with the offending IP. The atomic counter change keeps that log behavior.

No project glossary or ADR constrains this work. The vocabulary used here is the vocabulary already used by the code: client, session, event, reservation, state, rate limiter, `saveload`, and GOB file.
