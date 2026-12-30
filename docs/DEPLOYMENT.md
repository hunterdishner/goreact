# Deploying sillplate to DigitalOcean App Platform

sillplate deploys as a single App Platform service: Go API plus built React static files on port `8080`, with a managed PostgreSQL database.

## Overview

| Piece | Location |
|-------|----------|
| App spec template | `.do/app.template.yaml` |
| Setup wizard | `scripts/setup-deploy.mjs` |
| Deploy runner | `scripts/deploy.mjs` |
| Release workflow | `.github/workflows/deploy-digitalocean.yml` |

The template builds the frontend, compiles the API and migrate binary, runs migrations on boot, then starts the server. `APP_BASE_URL`, `UI_BASE_URL`, and `CORS_ORIGINS` bind to the deployed origin (`__APP_URL_BIND__` in the template — e.g. `https://example.com` or the default `*.ondigitalocean.app` URL).

## First-time setup

> `scripts/setup-deploy.mjs` and `scripts/deploy.mjs` are placeholders and only print their planned steps. Until they are implemented, fill in `.do/app.template.yaml` by hand, save it as `app.yaml`, and run `doctl apps create --spec app.yaml`.

1. Install [doctl](https://docs.digitalocean.com/reference/doctl/) and authenticate (`doctl auth init`).
2. Create a managed PostgreSQL database in DigitalOcean (or use an existing cluster).
3. Copy `.env.example` → `.env` and fill production values (see [vendor secrets](#vendor-secrets-checklist) below). Never commit `.env`.
4. Run the setup wizard:

   ```bash
   node scripts/setup-deploy.mjs
   ```

   This reads `.env`, substitutes placeholders in `.do/app.template.yaml`, and writes a gitignored `app.yaml` for `doctl`.

5. Create or update the app:

   ```bash
   node scripts/deploy.mjs
   ```

   The script verifies `doctl` auth and runs `doctl apps create` (first time) or `doctl apps update` (subsequent deploys).

## GitHub Actions release deploy

After the app exists in DigitalOcean:

1. In the GitHub repo, set **Secrets** → `DIGITALOCEAN_ACCESS_TOKEN` (DO personal access token with App Platform scope).
2. Set **Variables** → `DIGITALOCEAN_APP_NAME` (must match the `name` field in `app.yaml`).
3. Publish a GitHub **release**. The workflow [deploy-digitalocean.yml](../.github/workflows/deploy-digitalocean.yml) uses `digitalocean/app_action/deploy@v2` to build and deploy on `release: published`.

For day-to-day iteration, `deploy_on_push: true` in the app spec can also deploy from the configured branch; release deploys are the documented production path.

## Environment contract

Placeholder variable names live in `.env.example`. Required vs optional at boot, callback URL shapes, and rebrand tokens are defined in:

- [docs/ENV.md](./ENV.md)
- [ADR 0001: Env placeholder contract](./adr/0001-env-placeholder-contract.md)

Production notes from the template:

- `APP_PORT` / `UI_PORT`: `8080` (single service serves API + SPA)
- `DB_SSLMODE`: `require`
- `COOKIE_SECURE` / `ENABLE_HSTS`: `true`
- `MIGRATE_DB_USER` / `MIGRATE_DB_PASSWORD`: optional; when set, migrations use admin credentials while the app uses `DB_USER` / `DB_PASSWORD`

Optional features (see ADRs below):

- **Storage:** omit all `SPACES_*` vars to run without object storage ([ADR 0002](./adr/0002-storage-noop-contract.md)).
- **Billing display:** `STRIPE_PRICE_ID` / `STRIPE_PRICE_ID_YEARLY` drive live amounts in the UI via Stripe API ([ADR 0003](./adr/0003-billing-ui-amounts.md)).

## Vendor secrets checklist

Configure these in vendor consoles and copy values into `.env` / App Platform env (no defaults — use your own keys).

### DigitalOcean

- [ ] Personal access token for `doctl` and `DIGITALOCEAN_ACCESS_TOKEN` (GitHub secret)
- [ ] Managed PostgreSQL: `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`
- [ ] (Recommended) Separate migration admin: `MIGRATE_DB_USER`, `MIGRATE_DB_PASSWORD`
- [ ] App name for `DIGITALOCEAN_APP_NAME` (GitHub variable) and `${APP_NAME}` in setup
- [ ] (Optional) Spaces credentials if enabling uploads: `SPACES_ENDPOINT`, `SPACES_REGION`, `SPACES_BUCKET`, `SPACES_ACCESS_KEY`, `SPACES_SECRET_KEY`

### Google OAuth

- [ ] Create OAuth 2.0 client in [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
- [ ] Authorized redirect URI: `https://example.com/auth/google/callback` (or `https://<your-app>.ondigitalocean.app/auth/google/callback` until custom domain is live)
- [ ] `GOOGLE_OAUTH_CLIENT_ID`, `GOOGLE_OAUTH_CLIENT_SECRET`
- [ ] `GOOGLE_OAUTH_REDIRECT_URL` must match the registered redirect exactly

### Stripe

- [ ] API keys from [Stripe Dashboard](https://dashboard.stripe.com/apikeys): `STRIPE_PUBLISHABLE_KEY`, `STRIPE_SECRET_KEY`
- [ ] Products/prices: `STRIPE_PRICE_ID`, optional `STRIPE_PRICE_ID_YEARLY`, optional `STRIPE_TRIAL_DAYS`
- [ ] Webhook endpoint: `https://example.com/stripe/webhook` (or App Platform URL) → `STRIPE_WEBHOOK_SECRET`
- [ ] Subscribe to events needed for subscription sync (checkout and customer subscription lifecycle)

### Resend

- [ ] API key from [Resend](https://resend.com/api-keys): `RESEND_API_KEY`
- [ ] Verify sending domain for `example.com` (or your production domain)
- [ ] `RESEND_FROM_EMAIL` e.g. `Sillplate <noreply@example.com>` after domain verification

### Application

- [ ] `SESSION_SECRET` — random string, minimum 32 characters (rotate per environment)

## Post-deploy checklist

- [ ] Migrations succeeded on first boot (`./bin/migrate` in run command)
- [ ] `GET /healthz` and `GET /readyz` return OK
- [ ] Google sign-in completes with production redirect URI
- [ ] Magic link email delivers from verified Resend domain
- [ ] Stripe Checkout and Customer Portal work; webhook deliveries succeed in Stripe Dashboard
- [ ] Custom domain `example.com` (or your domain) points to App Platform; `APP_BASE_URL` / `UI_BASE_URL` updated if needed

## Related ADRs

See [docs/adr/README.md](./adr/README.md) for the full index.

| ADR | Topic |
|-----|-------|
| [0001](./adr/0001-env-placeholder-contract.md) | Environment variables, placeholder brand, OAuth callback shapes |
| [0002](./adr/0002-storage-noop-contract.md) | Optional Spaces storage; `503 storage_unavailable` when unset |
| [0003](./adr/0003-billing-ui-amounts.md) | Live pricing from Stripe API; `/subscription` billing UX |
