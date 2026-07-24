# goreact frontend

Vite + React + TypeScript app for [goreact](https://goreact.com) (GoReact brand).

## Stack

- Vite 6, React 19, TypeScript
- react-router-dom 7
- Tailwind CSS 4 (light token set)

## Routes

| Route | Purpose |
|-------|---------|
| `/` | Marketing landing (logged out) |
| `/login` | Google OAuth + magic link shell |
| `/profile` | Account settings stub |
| `/subscription` | Stripe billing stub (ADR 0003 pricing placeholders) |
| `/dashboard` | Authenticated home stub |

## Dev

From the repo root, ensure `.env` sets `APP_PORT` (default 9000) and `UI_PORT` (default 5000).

```bash
cd frontend
npm install
npm run dev
```

The Vite dev server proxies `/api` to the Go API on `APP_PORT`.

## Build

```bash
cd frontend
npm install
npm run build
```

Output goes to `frontend/dist`. In production the Go server serves the built static files on the same port as the API.

## Auth and API

- `src/context/AuthContext.tsx` — session bootstrap via `GET /api/auth/status`
- `src/lib/api.ts` — same-origin fetches with `credentials: "include"` and CSRF on mutating requests

Auth and Stripe flows are stubbed until the backend auth/billing issues land.
