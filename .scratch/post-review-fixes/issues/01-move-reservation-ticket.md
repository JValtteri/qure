# 01: Move reservation ticket to its own feature directory

**What to build:** The reservation-timeslot bug is tracked under a feature dedicated to that bug, so the thread-safety directory contains only work that belongs to the thread-safety effort. A reviewer or agent scanning the tracker finds the ticket by its subject, not by the review that happened to uncover it.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] The ticket about canonical reservation timeslots is filed under a feature directory whose name describes reservation timeslot consistency.
- [ ] Its status, acceptance criteria and review comments are preserved verbatim in the move.
- [ ] No duplicate ticket remains under the original directory.
- [ ] Frontier scanning still finds the ticket as an open, unblocked issue.
