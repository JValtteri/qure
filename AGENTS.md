## Agent skills

### Issue tracker

Issues and specs live as local markdown files in `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

### Git

Local commit should be made at the end of a task.
When merging branches, prefer rebase.
Never push to `main`, or merge into a local `main` that will be pushed: repo rules forbid it.
All changes go through a pull request and must pass the test suite. Do the work on a branch.

### Timezones in client tests (recurring CI failure, 3+ times)

All code and tests must work regardless of the timezone they are run in. CI runs in a 
different timezone and will fail if this isn't taken into account.

- Never assert on, or type in, hardcoded local clock times derived from epoch fixtures.
  Assert on timezone-independent text (ids, names), or compute the expected string from the
  fixture with the same `Date` formatting the code uses.
- Before committing a client test that involves times, run it in more than one timezone:
  `TZ=UTC npx jest <path>` and `TZ=America/Los_Angeles npx jest <path>`.
