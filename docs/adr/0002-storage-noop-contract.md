# ADR 0002: Storage no-op contract when env unset

- **Status:** Accepted
- **Date:** 2026-07-24
- **Issue:** [hunterdishner/sillplate#8](https://github.com/hunterdishner/sillplate/issues/8)
- **Related:** [ADR 0001](0001-env-placeholder-contract.md) (env names), goangular optional Spaces pattern

## Context

sillplate ports optional S3-compatible object storage (DigitalOcean Spaces) from goangular. Storage is a **stub capability**: routes and client helpers ship with the template, but production may run without any `SPACES_*` credentials. Boot must succeed; callers need a stable, machine-readable signal when storage is off.

goangular already uses a nil `*spaces.Client` when env is incomplete and returns **503** from storage handlers. sillplate keeps that shape but standardizes the JSON error body and startup logging. The React shell has **no storage demo UI** (API + typed client only); see wayfinder frontend research.

## Decision

### Optional at boot

- All `SPACES_*` variables are **optional**. Missing or partial config must not prevent the server from starting.
- The storage client constructor returns `(nil, nil)` when storage is not fully configured (same rule as goangular `spaces.Configured`).
- **Configured** means every required key is non-empty after trim:
  - `SPACES_ENDPOINT`
  - `SPACES_REGION`
  - `SPACES_BUCKET`
  - `SPACES_ACCESS_KEY`
  - `SPACES_SECRET_KEY`
- Tunables (`SPACES_OBJECT_PREFIX`, `SPACES_MAX_IMAGE_BYTES`, presign TTL minutes) may use defaults when the five required keys are set; they do not alone enable storage.

### Routes always registered

Authenticated storage routes are **always** mounted under the authed `/api/...` group (behind session auth), matching goangular:

| Method | Path | Purpose |
|--------|------|---------|
| `POST` | `/api/storage/presign-put` | Mint presigned PUT for a user-scoped object key |
| `GET` | `/api/storage/get-url?key=...` | Mint presigned GET for a key owned by the caller |

When the storage client is `nil`, handlers are **inert**: they do not call S3/Spaces. They respond immediately with the unavailable contract below. Route registration does not depend on env.

Unauthenticated requests still receive **401** from auth middleware before the handler runs.

### HTTP response when storage unavailable

For any storage route when the client is `nil`:

- **Status:** `503 Service Unavailable`
- **Content-Type:** `application/json`
- **Body (exact shape):**

```json
{"error":"storage_unavailable"}
```

No other fields, no plain-text `http.Error` body. Clients and tests should key off the stable code `storage_unavailable`.

This applies only to the “not configured” path. Other failures (bad JSON, wrong content type, foreign object key) keep their own status codes (`400`, `401`, `500`, etc.).

### Logging

- **Startup (once):** If storage is not configured, log a single **info** line, e.g. `storage: disabled (SPACES_* not fully set)`.
- **Per request:** Do **not** log at error level for each `503` caused by a nil client. At most one **debug** (or info) line per process lifetime for “storage request while disabled” is acceptable if implementers want a trace hook; default is silent per request after startup.
- Misconfiguration that prevents client construction when all five keys *are* set (invalid endpoint, bad credentials at init) may still `log.Fatalf` or error at startup — that is a broken config, not the no-op case.

### Behavior when configured

When all required `SPACES_*` vars are set and the client is non-nil, behavior follows goangular:

- User-scoped keys: `{prefix}/users/{userID}/{uuid}{ext}`
- Image content types only for presign-put: `image/jpeg`, `image/png`, `image/webp`
- Successful presign-put returns JSON: `object_key`, `put_url`, `put_headers`
- Successful get-url returns JSON: `{"url":"<presigned-url>"}`

### Frontend / template scope

- No storage upload UI, gallery, or demo page in the sillplate template.
- A thin API client may expose `presignPut` / `getUrl` helpers for product code; the shell does not call them.

## Consequences

### Positive

- Local and CI can run without Spaces credentials.
- Deploy templates can omit `SPACES_*` until a product needs uploads.
- Callers get a single stable error code instead of parsing plain-text 503 bodies.

### Negative / tradeoffs

- Authenticated users hitting storage routes without backend config always see 503, not a feature flag in JSON.
- Partial `SPACES_*` sets are treated as disabled (nil client), same as goangular; operators must set all five or none.

## References

- goangular: `services/spaces/spaces.go` (`New` → nil when unset), `router/api_storage.go` (503 on nil client)
- Wayfinder research: `docs/wayfinder/research-goangular-saas-surface.md` (optional Spaces, nil client / 503)
- Env names: ADR 0001 / `SPACES_*` list in deploy research
