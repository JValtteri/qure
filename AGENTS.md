## Agent skills

### Issue tracker

Issues and specs live as local markdown files in `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

### Git

Local commit should be made at the end of a task.
When merging branches, prefer rebase.
Never push to `main`, or merge into a local `main` that will be pushed: repo rules forbid it.
All changes go through a pull request and must pass the test suite. Do the work on a branch,
push the branch, and leave creating and merging the PR to the maintainer.

### Timezones in client tests (recurring CI failure, 3+ times)

The developer machine runs in Europe/Helsinki (UTC+2/+3); GitHub Actions runs in **UTC**.
The client formats times in the local timezone, so a test that hardcodes a rendered
time (e.g. `'02:00'`) or a local clock time passes locally and fails in CI.

- Never assert on, or type in, hardcoded local clock times derived from epoch fixtures.
  Assert on timezone-independent text (ids, names), or compute the expected string from the
  fixture with the same `Date` formatting the code uses.
- Before committing a client test that involves times, run it in more than one timezone:
  `TZ=UTC npx jest <path>` and `TZ=America/Los_Angeles npx jest <path>`.
