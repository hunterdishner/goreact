# goreact frontend

Vite + React app root for [goreact](https://goreact.com) (placeholder brand).

## Status

Layout prototype only. Full Vite scaffold, routing, auth context, and pages land in follow-up PRs.

## Planned routes

| Route | Purpose |
|-------|---------|
| `/` | Marketing landing (logged out) |
| `/login` | Google OAuth + magic link |
| `/profile` | Account settings |
| `/subscription` | Stripe billing |
| `/dashboard` | Authenticated stub dashboard |

## Dev (planned)

```bash
npm install
npm run dev
```

Runs on `UI_PORT` (default 5000) while the Go API serves on `APP_PORT` (default 9000).
