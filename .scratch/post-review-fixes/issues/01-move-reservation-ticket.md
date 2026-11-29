# 01: Move reservation ticket to its own feature directory

**What to build:** The reservation-timeslot bug is tracked under a feature dedicated to that bug, so the thread-safety directory contains only work that belongs to the thread-safety effort. A reviewer or agent scanning the tracker finds the ticket by its subject, not by the review that happened to uncover it.

**Blocked by:** None (can start immediately).

**Status:** resolved
Type: task

- [x] The ticket about canonical reservation timeslots is filed under a feature directory whose name describes reservation timeslot consistency.
- [x] Its status, acceptance criteria and review comments are preserved verbatim in the move.
- [x] No duplicate ticket remains under the original directory.
- [x] Frontier scanning still finds the ticket as an open, unblocked issue.

## Answer

The reservation-timeslot ticket now lives in its own subject-named feature directory with status, criteria and comments preserved verbatim and no duplicate left behind.

## Comments

- Merged `prf/01-move-reservation-ticket` (implementer commit `65c5f74`) into `post-review-fixes-integration` as merge commit `fd7e86c`; no conflicts, ort recorded a 100% rename to `.scratch/reservation-timeslot-consistency/issues/01-canonical-reservation-timeslots.md`. Verified with `git diff 8d36d74 fd7e86c` (rename only, no content change), a directory listing (no duplicate under `.scratch/thread-safety/issues/`), and the moved ticket's state (`Status: ready-for-agent`, `Blocked by: None`, so frontier scanning still finds it open and unblocked).
