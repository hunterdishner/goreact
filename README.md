# Sillplate

Thin Go + React SaaS starter, named for the sill plate: the first piece of a building's frame, fixed to its foundation. Ships auth (Google OAuth + magic link), Stripe billing, PostgreSQL, optional object storage, and DigitalOcean App Platform deploy scaffolding.

## Stack

| Layer | Choice |
|-------|--------|
| API | Go 1.26+, [chi](https://github.com/go-chi/chi) router |
| UI | React 19 + Vite + TypeScript (`frontend/`) |
| Database | PostgreSQL + [golang-migrate](https://github.com/golang-migrate/migrate) |
| Auth | Google OAuth + magic link (Resend) |
| Billing | Stripe Checkout + Customer Portal |
| Hosting | DigitalOcean App Platform |

## Repo layout

```
├── main.go              # API entry
├── app/                 # Dependency wiring and server lifecycle
├── config/              # Env config struct
├── router/              # HTTP routes (auth, API, Stripe, static SPA)
├── db/                  # PostgreSQL access + migrations (db/schema/)
├── services/            # Domain services (email workflows)
├── services/email/      # Resend integration
├── services/spaces/     # Optional S3-compatible storage (DigitalOcean Spaces)
├── cmd/migrate/         # Migration runner
├── frontend/            # Vite React app
├── scripts/             # DO deploy setup and deploy helpers
├── .do/                 # App Platform template (app.template.yaml)
├── Procfile             # overmind processes (migrate, frontend, api, stripe)
└── docs/                # Deployment notes, env guide, ADRs
```

## Local development

Prerequisites: `git`, `go`, `node`/`npm`, `air`, `overmind`, `postgresql`, `direnv`, and the [Stripe CLI](https://stripe.com/docs/stripe-cli) for webhook forwarding.

```bash
git clone https://github.com/hunterdishner/sillplate.git
cd sillplate
cp .envrc.template .envrc   # fill placeholders, then: direnv allow
overmind s                  # Procfile: migrate, frontend, api, stripe listen
```

Default ports: API `9000`, UI `5000`.

`overmind` starts migrations via `go run ./cmd/migrate` before the API. To run migrations manually:

```bash
go run ./cmd/migrate
```

### Production-like local check

Build the Vite app, then run the Go server. It serves `frontend/dist` with SPA fallback (deep links return `index.html`). API routes (`/api`, `/auth`, `/stripe`, `/healthz`, `/readyz`) are unchanged. If `frontend/dist` is missing, the server logs a warning and runs API-only.

```bash
cd frontend && npm run build && cd ..
go run .
```

## Environment

- **Local dev:** copy `.envrc.template` → `.envrc`, fill values, then `direnv allow`.
- **Placeholder names:** `.env.example`
- **Boot contract:** [docs/ENV.md](docs/ENV.md) and [ADR 0001](docs/adr/0001-env-placeholder-contract.md)
- **Production deploy:** see [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)

## Deploy

```bash
# fill in .do/app.template.yaml and save it as app.yaml (gitignored), then:
doctl apps create --spec app.yaml
```

`scripts/setup-deploy.mjs` and `scripts/deploy.mjs` are placeholders that will automate these steps; for now they only print what they will do.

Publishing a GitHub release triggers [.github/workflows/deploy-digitalocean.yml](.github/workflows/deploy-digitalocean.yml) (requires `DIGITALOCEAN_ACCESS_TOKEN` and `DIGITALOCEAN_APP_NAME`).

Full checklist: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

## Architecture decisions

See the [ADR index](docs/adr/README.md):

- [0001 — Env placeholder contract](docs/adr/0001-env-placeholder-contract.md)
- [0002 — Storage no-op when env unset](docs/adr/0002-storage-noop-contract.md)
- [0003 — Billing UI amounts from Stripe API](docs/adr/0003-billing-ui-amounts.md)
