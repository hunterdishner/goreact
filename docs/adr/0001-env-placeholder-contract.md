# ADR 0001: Env placeholder and rebrand contract

**Status:** Accepted  
**Date:** 2026-07-24  
**Issue:** [hunterdishner/sillplate#6](https://github.com/hunterdishner/sillplate/issues/6)  
**Implements:** Greppable placeholder brand/domain strings and canonical environment variable names for the thin Go + React port (goangular-derived SaaS shell).

## Context

sillplate is a curated port of the goangular SaaS boilerplate (auth, email, Stripe, Postgres, optional Spaces, deploy scaffolding) without product domain, Angular, or AI. Before application code lands, we need a single contract that answers:

- Which **placeholder strings** (brand, domain, email, URLs) appear in templates, docs, and example config so a future rebrand is a reliable search-and-replace plus env edit.
- Which **environment variable names** the app and deploy tooling use, aligned with goangular where possible.

Issue #7 will add `.env.example` and `.envrc.template` from this list. This ADR does not ship those files.

## Decision

### Placeholder brand strings (greppable)

Use these literals everywhere a brand or domain stub is needed (README, email templates, legal copy placeholders, deploy template comments, example env values):

| Token | Use |
|-------|-----|
| `sillplate` | Lowercase slug: repo/module hints, object prefixes, package names, CLI banners |
| `Sillplate` | Title case: user-facing product name in UI and email subjects |
| `example.com` | Placeholder (reserved) apex domain for URLs and mailbox domains |

Do not introduce alternate spellings (e.g. `sill-plate`, `Sill Plate`) in committed placeholders.

### Email from-address stubs

| Address | Role |
|---------|------|
| `noreply@example.com` | **Default** transactional from-address (`RESEND_FROM_EMAIL`) — magic links, welcome mail |
| `support@example.com` | Human support contact in footer/help copy; not the default sender |

Recommended `RESEND_FROM_EMAIL` placeholder:

```text
Sillplate <noreply@example.com>
```

### URL and callback shapes

All auth callbacks and magic-link targets are rooted at **`APP_BASE_URL`** (the API origin), not `UI_BASE_URL`.

| Flow | Path pattern | Example (local) |
|------|----------------|-----------------|
| Google OAuth redirect | `{APP_BASE_URL}/auth/google/callback` | `http://localhost:9000/auth/google/callback` |
| Magic link request | `POST {APP_BASE_URL}/auth/magic-link` | — |
| Magic link verify | `{APP_BASE_URL}/auth/magic-link/verify?token=…` | `http://localhost:9000/auth/magic-link/verify?token=…` |

Production Google OAuth redirect in vendor consoles: `https://example.com/auth/google/callback` when API and UI share one host; otherwise use the deployed `APP_BASE_URL` value.

Other stable auth routes (no env suffix; same host as API): `/auth/csrf-token`, `/auth/status`, `/auth/logout`, `/auth/google` (start).

Post-login redirects (UI, on `UI_BASE_URL`): `/dashboard`. Stripe Checkout success/cancel and Customer Portal return URLs use `/subscription?...` on the UI origin (see ADR 0003) — document in app code when implemented; not separate env vars.

### Canonical environment variables

Names follow goangular's `config.Config` and `.env.example` unless noted. **OpenRouter / AI variables are out of scope** and must not appear in sillplate templates or config.

#### Required at boot (process exits if missing or invalid)

| Variable | Notes |
|----------|--------|
| `APP_PORT` | API listen port (e.g. `9000` local; `8080` typical on DO App Platform) |
| `UI_PORT` | Dev UI port (e.g. `5000`); used by Procfile/Vite, not API listen in prod combined mode |
| `APP_BASE_URL` | Full API origin, no trailing slash (e.g. `http://localhost:9000`) |
| `UI_BASE_URL` | Full UI origin for redirects/CORS (e.g. `http://localhost:5000`) |
| `CORS_ORIGINS` | Comma-separated allowed origins (local: match `UI_BASE_URL`) |
| `DB_USER` | Postgres application user |
| `DB_NAME` | Postgres database name |
| `GOOGLE_OAUTH_CLIENT_ID` | GCP OAuth client |
| `GOOGLE_OAUTH_CLIENT_SECRET` | GCP OAuth secret |
| `GOOGLE_OAUTH_REDIRECT_URL` | Must equal `{APP_BASE_URL}/auth/google/callback` |
| `SESSION_SECRET` | Random string, minimum 32 characters |

#### Required for database connectivity (defaults exist; empty password allowed only if auth method permits)

| Variable | Default | Notes |
|----------|---------|--------|
| `DB_HOST` | `localhost` | |
| `DB_PORT` | `5432` | |
| `DB_PASSWORD` | empty | Required in practice for managed Postgres |
| `DB_SSLMODE` | `disable` | One of `disable`, `require`, `verify-ca`, `verify-full` |

#### Optional at boot (unset = feature disabled; matching APIs return 503)

| Group | Variables |
|-------|-----------|
| Migration admin | `MIGRATE_DB_USER`, `MIGRATE_DB_PASSWORD` — if unset, migrations use `DB_USER` / `DB_PASSWORD` |
| Security tuning | `COOKIE_SECURE` (default `true`), `ENABLE_HSTS` (default `true`), `CSP_HEADER` |
| Resend | `RESEND_API_KEY`, `RESEND_FROM_EMAIL` — unset: no outbound email; magic-link request may fail gracefully or no-op per handler |
| Stripe | `STRIPE_PUBLISHABLE_KEY`, `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_PRICE_ID`, `STRIPE_PRICE_ID_YEARLY`, `STRIPE_TRIAL_DAYS` (default `0`) |
| Spaces (S3-compatible) | `SPACES_ENDPOINT`, `SPACES_REGION`, `SPACES_BUCKET`, `SPACES_ACCESS_KEY`, `SPACES_SECRET_KEY`, `SPACES_OBJECT_PREFIX` (default `dev`), `SPACES_MAX_IMAGE_BYTES`, `SPACES_PRESIGN_PUT_MINUTES`, `SPACES_PRESIGN_GET_MINUTES` |

#### Explicitly excluded (do not add to sillplate)

- `OPENROUTER_API_KEY`, `OPENROUTER_MODEL`, `OPENROUTER_HTTP_REFERER`, `OPENROUTER_APP_TITLE`
- Any other AI/LLM provider keys

### Local vs production placeholder values

| Setting | Local placeholder | Production placeholder |
|---------|-------------------|------------------------|
| `APP_BASE_URL` | `http://localhost:9000` | `https://example.com` (or App Platform URL until custom domain) |
| `UI_BASE_URL` | `http://localhost:5000` | `https://example.com` when Go serves the SPA on the same host |
| `GOOGLE_OAUTH_REDIRECT_URL` | `http://localhost:9000/auth/google/callback` | `https://example.com/auth/google/callback` |
| `RESEND_FROM_EMAIL` | `Sillplate <noreply@example.com>` | same domain after Resend domain verification |
| `COOKIE_SECURE` / `ENABLE_HSTS` | `false` / `false` | `true` / `true` |

Deploy tooling (`scripts/setup-deploy.mjs`, `.do/app.template.yaml`) may bind `APP_URL` / `__APP_URL_BIND__` to production URL; generated `app.yaml` and filled `.env` stay gitignored.

### Rebrand procedure

1. Replace greppable brand tokens (`sillplate`, `Sillplate`, `example.com`) across the repo.
2. Update `RESEND_FROM_EMAIL` and any visible `support@example.com` references.
3. Re-register OAuth redirect URIs and Stripe webhooks for the new domain.
4. Rotate `SESSION_SECRET` and vendor API keys per environment; never commit real secrets.

## Consequences

- **Positive:** One ADR answers issue #6; #7 can implement `.env.example` / `.envrc.template` without renaming debates.
- **Positive:** goangular operators can map env vars 1:1 minus OpenRouter.
- **Negative:** Product name is fixed to placeholder strings until an intentional rebrand pass.
- **Follow-up:** #7 ships example env files using only the variable names and placeholder values listed here.

## References

- goangular `config/config.go`, `.env.example` (local clone)
- `docs/wayfinder/research-goangular-saas-surface.md` (uncommitted reference)
- `docs/wayfinder/research-goangular-deploy-scaffolding.md` (uncommitted reference)
