# Client lint refactor

Status: approved

## Problem Statement

`npm run lint` fails with 52 errors and 11 warnings after the ESLint 10 /
react-hooks 7 upgrade. The build and test suite pass. The new rules expose
three design problems: deliberate app-wide signal writes through component
props, local state mirroring signal/prop data through effects, and loose `any`
types. Earlier client specs already recorded these as pre-existing baseline
lint debt.

## Decisions

- Make lint clean by changing code, leaving ESLint configuration and rule
  strength intact. Clean all 63 findings, including warnings.
- Introduce a dedicated app state module with named actions and a test reset
  seam. It owns only the app-wide view/auth/refresh state; feature-local state
  stays local. Components read values through existing props where convenient,
  but all writes go through actions.
- Remove the timeslot signal. The event editor owns editable rows, the row
  editor is controlled, and the API payload is derived at save time.
- Use stable loaders with generation guards and complete dependencies for
  fetch effects. Do not add unstable functions to dependency lists.
- Reset editable drafts with keyed remounts of the smallest component that owns
  the draft, rather than with mirror effects.
- Use typed API models and `unknown` narrowing instead of `any`; no new runtime
  validation dependency.
- Add focused characterization tests before refactoring and keep the existing
  tests green throughout.
- Unrelated bugs found during the investigation are documented separately in
  `.scratch/client-unrelated-bugs/` and are not part of this effort.

## Verification

Every ticket keeps tests and build green. The final ticket makes `npm run lint`
pass with zero errors and zero warnings, then runs the full test suite, build,
and a local commit.
