# goreact

**Layout prototype** for [issue #7](https://github.com/hunterdishner/goreact/issues/7): a thin Go + React SaaS starter targeting [goreact.com](https://goreact.com) (placeholder brand).

This branch is structure and placeholders only — not a working auth/billing stack yet. Use it to review folder layout before implementation PRs land.

## Stack (planned)

| Layer | Choice |
|-------|--------|
| API | Go, chi router |
| UI | React + Vite (`frontend/`) |
| Database | PostgreSQL + golang-migrate |
| Auth | Google OAuth + magic link (Resend) |
| Billing | Stripe Checkout + Customer Portal |
| Hosting | DigitalOcean App Platform |

## Repo layout

```
├── main.go              # API entry (stub)
├── app/                 # Dependency wiring
├── config/              # Env config struct
├── router/              # HTTP routes (chi)
├── db/                  # PostgreSQL + migrations (db/schema/)
├── services/email/      # Resend integration
├── services/spaces/     # Optional S3-compatible storage
├── cmd/migrate/         # Migration runner
├── frontend/            # Vite React app (not gui/)
├── scripts/             # DO deploy setup/deploy
├── .do/                 # App Platform template
└── docs/                # Deployment notes + ADR index
```

## Local development (planned)

Prerequisites: `git`, `go`, `node`/`npm`, `air`, `overmind`, `postgresql`, `direnv`, optional `stripe` CLI.

```bash
git clone https://github.com/hunterdishner/goreact.git
cd goreact
cp .envrc.template .envrc   # fill placeholders, then: direnv allow
overmind s                  # Procfile: migrate, frontend, api, stripe
```

Default ports: API `9000`, UI `5000`.

### Production-like local check

Build the Vite app, then run the Go server. It serves `frontend/dist` with SPA fallback (deep links return `index.html`). API routes (`/api`, `/auth`, `/stripe`, `/healthz`, `/readyz`) are unchanged. If `frontend/dist` is missing, the server logs a warning and runs API-only.

```bash
cd frontend && npm run build && cd ..
go run .
```

## Environment

Copy `.envrc.template` → `.envrc` for local dev (direnv). For DigitalOcean setup, also maintain a `.env` file — see `docs/DEPLOYMENT.md`.

Placeholder variable names live in `.env.example`. Full contract is documented in ADR 0001 (sibling PR).

## Deploy (planned)

```bash
node scripts/setup-deploy.mjs   # generates gitignored app.yaml
node scripts/deploy.mjs         # doctl create/update
```

Release publishes trigger `.github/workflows/deploy-digitalocean.yml`.

## What is intentionally missing

- OpenRouter / AI endpoints
- Product domain from reference repos (goangular cake demo, simulatedmedia embeds)
- Orgs / teams
- ADRs 0001–0003 (owned by sibling PRs — see `docs/adr/README.md`)
- Real migrations, auth handlers, and React pages

## Research

Wayfinder research notes (not committed here by default) informed this layout:

- `docs/wayfinder/research-goangular-saas-surface.md`
- `docs/wayfinder/research-goangular-deploy-scaffolding.md`
- `docs/wayfinder/research-simulatedmedia-frontend-shell.md`
