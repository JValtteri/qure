# 04: Language selector updates state during render

**Suspected bug:** The language selector reads localStorage and calls the
language setter during render when a stored locale exists. It also writes
localStorage directly instead of using the repository's storage helper.

**Status:** needs-review

Type: bug

Ticket: none (documentation only)

- [ ] Confirm that the language provider is the single owner of locale initialization.
- [ ] Remove the render-phase state update.
- [ ] Decide whether direct localStorage access is intentional or should use
      the storage helper.
- [ ] Add a test for initial locale and language switching.
- [ ] Decide whether this is already covered by client-lint-refactor ticket 07.

## Comments

Found while reading the translation context. This is a real render-phase update
but was not reported by the current lint rules. It is deliberately folded into
the approved translation ticket; recorded here so it is not lost.
