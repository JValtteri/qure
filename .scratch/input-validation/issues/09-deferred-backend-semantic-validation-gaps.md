# 09: Deferred backend semantic validation gaps

**What to build:** Not in scope for the DoS-focused validation pass. Track the missing backend semantic/business validations discovered during the input-validation design review so they can be prioritized separately.

**Blocked by:** None.

**Status:** reported

Type: improvement

- [ ] Decide and implement backend email-format validation policy (if desired beyond DoS caps).
- [ ] Validate event time semantics (`DtEnd > DtStart`, acceptable timestamp ranges, past-date policy).
- [ ] Validate reservation timeslot existence/association for the target event and any business max-party rules beyond hard DoS caps.
- [ ] Validate event/timeslot structural semantics not required for the DoS-focused pass.

## Comments

Reported during grilling for input validation. Current pass intentionally limits backend per-request checks to cheap DoS/data-safety caps (size/count/length/whitelist/required) due limited hardware and low-overhead requirement.
