# 01: Backend strict decode gate

**What to build:** A central strict request-decode gate for JSON-body API endpoints that protects limited server resources. It keeps the existing request size limit, rejects malformed/unknown/trailing-token/oversized/unreadable JSON bodies with HTTP 400 and a structured field-error payload, allows empty/no body only for existing no-input endpoints, and logs each rejected bad request with method, path, source IP, and best-effort user (or `-`) without logging passwords or secrets.

**Blocked by:** None (can start immediately).

**Status:** resolved

- [x] JSON-body requests are decoded through one strict gate (unknown fields disallowed, trailing tokens rejected); bad JSON is not converted into zero-value requests.
- [x] Existing request size limit (`REQUEST_SIZE_LIMIT`, default 30720 bytes) remains enforced; oversized/unreadable bodies are rejected with HTTP 400.
- [x] Validation/decode failures return `{"Error":"invalid request","Fields":{...}}` (PascalCase) with appropriate field keys when known.
- [x] Existing no-input endpoints still accept empty/no body; JSON bodies on those endpoints are still strict when present.
- [x] Each rejected bad request logs one stdlib line containing reason, method, path, remote_ip, and user (`-` when unavailable); no passwords/secrets/raw sensitive payloads are logged.

## Comments

Resolved on `input-validation-integration` (review fixes through bf0b4e2).
