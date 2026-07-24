# Deploying goreact to DigitalOcean App Platform

**Status:** stub — full guide lands with deploy scaffolding implementation.

## Overview

goreact deploys as a single App Platform service: Go API + built React static files on port 8080, with a managed PostgreSQL database.

This layout mirrors the goangular deploy pattern (adapted for React in `frontend/`). See wayfinder research:

- `docs/wayfinder/research-goangular-deploy-scaffolding.md`

## Planned flow

1. Copy `.env.example` → `.env` with production values
2. Run `node scripts/setup-deploy.mjs` → generates gitignored `app.yaml` from `.do/app.template.yaml`
3. Run `node scripts/deploy.mjs` → `doctl apps create` or `apps update`
4. Configure GitHub repo secrets/vars for release deploys:
   - `DIGITALOCEAN_ACCESS_TOKEN`
   - `DIGITALOCEAN_APP_NAME`

Release publishes trigger `.github/workflows/deploy-digitalocean.yml`.

## Environment contract

Placeholder names live in `.env.example`. The full required/optional split is documented in **ADR 0001** (sibling PR — not created in this layout prototype).

## Post-deploy checklist (planned)

- Create app DB user with limited privileges (migrations use `MIGRATE_DB_*`)
- Set Google OAuth redirect to `https://<app>.ondigitalocean.app/auth/google/callback`
- Register Stripe webhook endpoint
- Verify Resend sending domain

## Related ADRs

See `docs/adr/README.md` for the ADR index. ADRs 0001–0003 are owned by sibling PRs.
