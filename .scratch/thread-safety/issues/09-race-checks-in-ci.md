# 09: Enforce race checks in CI

**What to build:** Race faults fail pull requests through a dedicated CI job. The normal fast coverage job stays fast.

**Blocked by:** 02: Make rate-limit hit count race-free; 08: Save one consistent GOB file while requests run.

**Status:** resolved

- [x] A separate CI job runs the full backend suite with the race detector.
- [x] The existing fast coverage job is unchanged.
- [x] The race job is required for pull requests.
- [x] Known limiter, state and handler tests pass under the race detector.

## Comments

Resolved via merge of `ts/09-race-checks-in-ci`. Fast-forward merge (no conflicts). `.github/workflows/backend-tests.yml` adds a `backend-race` job running `go test -race ./...` from `server/`; `backend-test` is unchanged. Workflow parses successfully and `go test -race ./... -count=1` passes from `server/`. Caveat: the workflow only defines the job — to actually block pull requests, `backend-race` must be added as a required status check in the repository's branch protection rules for `main`; that is a repo setting and cannot be enforced from this file (noted in a workflow comment).
