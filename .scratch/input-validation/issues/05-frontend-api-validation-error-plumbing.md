# 05: Frontend API validation error plumbing

**What to build:** Minimal frontend API plumbing that can detect backend validation failures from the new 400 contract and expose structured field errors to calling UI code. This enables form components to mark invalid inputs with the existing `.wrong` style without adding a new validation/UI library.

**Blocked by:** 01 - Backend strict decode gate.

**Status:** ready-for-agent

- [ ] Frontend request handling can parse 400 JSON responses containing `Error` and `Fields` and surface them as a small typed error/value usable by callers.
- [ ] Existing non-validation API behavior remains intact for successful responses and non-400 failures.
- [ ] No new runtime validation dependency is added.
- [ ] Affected API call sites can distinguish field-mapped validation failures from generic failures.
