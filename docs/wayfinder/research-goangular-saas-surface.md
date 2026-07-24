# Research: goangular SaaS-shared vs product-specific surface

**Source:** local clone `/Users/hunter/dev/github.com/goangular`  
**Ticket:** hunterdishner/goreact#2  
**Branch:** `research/goangular-saas-surface`  
**Decision context:** thin curated Go + React port — keep auth/email/Stripe/Postgres/optional Spaces/DO+GH scaffolding; drop OpenRouter/AI, orgs/teams, and product domain.

---

## Verdict

goangular is already mostly a **single-user SaaS shell** plus a **cake-design product demo**. There are **no orgs/teams** tables or routes. The thin port should copy the shell (config, chi router patterns, session auth, Resend workflows, Stripe billing, migrations, optional Spaces, DO/GH deploy) and leave behind OpenRouter, cake APIs, Angular GUI, and unused email helpers.

---

## Keep / port (SaaS boilerplate)

| Area | What to port | Notable paths |
|------|----------------|---------------|
| App wiring | Config load → DB pool → email (Resend or mock) → optional Spaces → chi router → listen | `main.go`, `app/app.go` |
| Config | Env-driven `Config` + `Validate`, DB URL builders, CORS split, CookieSecure/HSTS/CSP | `config/config.go`, `.env.example` |
| Router shell | chi mux, logger/recoverer, CORS, security headers, CSRF (skip Stripe webhook), session cleanup ticker, healthz/readyz | `router/router.go`, `router/middleware.go`, `router/health.go` |
| Auth (Google) | OAuth code flow, state cookie, upsert by email/`google_sub`, session cookie | `router/auth_google.go`, `router/auth.go` |
| Auth (magic link) | Request + verify, hashed one-time tokens, welcome-on-first-login flag | `router/auth_magic.go`, `db/magic_link.go` |
| Sessions / me | HttpOnly session cookie (SHA-256 hash in DB), `/auth/status`, `/auth/logout`, `/api/me`, `requireAuth` | `router/auth.go`, `db/sessions.go`, `db/users.go` |
| Email | `email.Service` interface, Resend + mock, **welcome** + **magic-link** HTML only | `services/email/*`, `services/email_workflows.go` (trim to those two) |
| Stripe | Checkout + Customer Portal + webhook + sync + subscription status + public config; monthly/yearly price IDs; trial days | `router/stripe.go`, Stripe columns in users |
| Postgres | pgx pool + retry; users/sessions/magic_link_tokens; email-lower uniqueness; optional `google_sub` | `db/db.go`, `db/users.go`, `db/sessions.go`, `db/magic_link.go`, `db/schema/000001_*.sql`–`000003_*.sql` |
| Migrations | golang-migrate from `file://db/schema`, separate migrate binary, optional `MIGRATE_DB_*` | `cmd/bootstrap.go` |
| Object storage | Optional S3/Spaces client; nil when env unset; auth’d presign put/get; user-scoped keys | `services/spaces/spaces.go`, `router/api_storage.go` |
| Static SPA serve | Prod: Go serves built UI + SPA fallback; API/auth/stripe paths stay backend | `router/static.go` (adapt dist path for React/Vite) |
| Deploy scaffolding | DO App Platform template, GH Actions release deploy, build: UI + server + migrate | `.do/app.template.yaml`, `.github/workflows/deploy-digitalocean.yml`, `scripts/setup-deploy.mjs`, `scripts/deploy.mjs` |
| Env contract | Keep required auth/DB/session keys; Stripe/Resend/Spaces optional with 503-when-unset pattern | `.env.example` (drop OpenRouter block) |

### Keep list (curated bullets)

1. **Google OAuth** — start/callback, state cookie, email identity merge with magic-link users.
2. **Magic link + Resend** — request/verify; send **magic-link** and **welcome** emails only.
3. **Cookie sessions** — hashed tokens, TTL, hourly cleanup, CSRF + security headers.
4. **Stripe Checkout + Portal + webhooks** — customer id + subscription fields on `users`.
5. **Postgres schema shape** — `users` / `sessions` / `magic_link_tokens` + numbered up/down migrations.
6. **Optional Spaces/S3** — no-op (nil client / 503) when env unset; user-prefixed object keys.
7. **chi router patterns** — public auth/stripe webhook; authed `/api/*` and billing routes.
8. **Config + `.env.example`** — APP/UI base URLs, CORS, CookieSecure, migrate admin user.
9. **DO + GitHub Actions scaffolding** — template YAML + release workflow + setup/deploy scripts.
10. **SPA static fallback** — serve React build from Go in production (same idea as Angular dist).

---

## Leave behind (product / unused / wrong stack)

| Item | Why | Paths |
|------|-----|-------|
| OpenRouter client + chat API | Explicit drop (AI) | `openrouter/`, `router/api_ai.go` |
| Cake design API + prompts | Product domain | `router/api_cake_design.go` |
| Angular GUI | React swap | entire `gui/` |
| Cake dashboard UI + service | Product UI | `gui/src/app/pages/dashboard/*`, `gui/src/app/cake-design.service.ts` |
| OpenRouter config / DO template keys | Tied to AI | `OPENROUTER_*` in `config.go`, `.env.example`, `.do/app.template.yaml` |
| Unused email helpers | Not in keep list; dead weight | `SendNotificationEmail`, `SendAdminAlert` in `email_workflows.go` |
| Orgs / teams | Not present in goangular — do not invent for goreact | — |
| Checked-in `app.yaml` with live secrets | Do not copy secrets; use `.do/app.template.yaml` + secrets injection only | `app.yaml` |
| Angular-specific dist detection | Replace with Vite/React output path | `detectUIBuildDir` candidates under `gui/dist/gui/browser` |
| Product legal copy (optional) | Reusable layout pattern only if needed; content is bakery/SaaS-specific | `gui/.../privacy-policy`, `terms-of-use`, `cookie-policy` |

### Leave-behind list (curated bullets)

1. **OpenRouter** package and `POST /api/ai/chat`.
2. **Cake design** `POST /api/ai/cake-design` and bakery system prompt.
3. **Entire Angular `gui/`** — rewrite auth/billing shell in React.
4. **Dashboard cake form** (kinds, ref photos, pitch generation).
5. **`OPENROUTER_*` env** and DO template entries for AI.
6. **Generic/admin email helpers** unused by auth flows.
7. **Orgs/teams** — absent; out of scope for thin port.
8. **Secret-bearing `app.yaml`** — template + CI secrets only.
9. **Angular dist path / package scripts** — replace with React build.
10. **Product-specific legal/marketing copy** unless rewritten for goreact brand.

---

## Notable file map (quick reference)

```
goangular/
  main.go, app/app.go, config/config.go
  cmd/bootstrap.go                    # migrations runner
  db/{db,users,sessions,magic_link}.go
  db/schema/000001_auth_tables.{up,down}.sql
  db/schema/000002_stripe_fields.{up,down}.sql
  db/schema/000003_magic_link.{up,down}.sql
  router/{router,middleware,auth,auth_google,auth_magic,stripe,static,health,api_storage}.go
  router/{api_ai,api_cake_design}.go  # LEAVE
  services/email/{email,resend,mock}.go
  services/email_workflows.go         # keep welcome + magic only
  services/spaces/spaces.go
  openrouter/                         # LEAVE
  gui/                                # LEAVE (patterns only)
  .do/app.template.yaml, .github/workflows/deploy-digitalocean.yml
  scripts/{setup-deploy,deploy}.mjs
```

---

## Risks / gaps for a React swap

1. **CSRF + credentials** — API expects `X-CSRF-Token` (from `/auth/csrf-token` or response header) and `withCredentials`. React fetch/axios must mirror Angular `HttpClient` cookie + CSRF behavior or POSTs fail with 403.
2. **Split-origin vs same-origin** — local: API `APP_PORT` + UI `UI_PORT` + CORS; prod: same host serves SPA. Vite proxy / env `apiBaseUrl` must match `APP_BASE_URL` / `UI_BASE_URL`.
3. **Post-login redirects** — Google/magic verify redirect to `/dashboard`; Stripe success/cancel/portal return to `/pricing?...`. React needs those routes (even if thin placeholders) or URL constants must change in Go.
4. **Static serve path** — `detectUIBuildDir` hardcodes Angular output; React/Vite typically `gui/dist` or `web/dist` — update and test SPA deep links + asset 404 vs index fallback.
5. **Auth UI surface to rebuild** — home magic-link form, check-email, auth guard, logout, subscription status / checkout buttons (dashboard today is cake-only; billing UI may be thin or missing vs Stripe URLs).
6. **Optional services semantics** — Spaces and Stripe return 503 when unset; OpenRouter does too — after drop, ensure React does not call removed `/api/ai/*`.
7. **Identity model** — email is the shared key across Google + magic link; port upsert/merge carefully or users duplicate.
8. **Do not port `app.yaml` secrets** — rotate anything historically committed in goangular; goreact should start from template + secret store only.
9. **Module rename** — all imports are `goangular/...`; port is a new module path under goreact, not a copy-paste of go.mod name.
10. **Image-only Spaces allowlist** — current client allows jpeg/png/webp only (cake refs). Fine for thin port; widen later if product needs other types.

---

## Recommended port order (for implementers)

1. Config + DB + migrations (auth + stripe + magic_link schemas as-is).
2. Auth (Google + magic + session + CSRF middleware) + Resend workflows.
3. Stripe routes + user billing columns.
4. Optional Spaces + storage routes.
5. Static SPA + React shell (login, check-email, dashboard stub, pricing stub).
6. DO template + GH Actions + deploy scripts (React build command substituted).
