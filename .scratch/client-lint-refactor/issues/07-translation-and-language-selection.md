# 07: Fix translation loading and language selection end-to-end

**What to build:** The UI starts in the stored language, the document language
follows the selected language, dictionaries load once, and switching language
works without render-phase state updates.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] Stored locale initializes the language provider once, not during render.
- [ ] Locale dictionaries are loaded once and looked up without loose types.
- [ ] The translation hook is exported from a module that only exports hooks.
- [ ] Existing translation mocks are updated for the new export location.
- [ ] Tests cover stored-language initialization and language switching.
