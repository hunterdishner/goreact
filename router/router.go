// Package router defines HTTP routing for goreact.
// Production wiring will use github.com/go-chi/chi/v5:
//   - middleware: logger, recoverer, CORS, security headers, CSRF
//   - routes: /auth/*, /api/*, /stripe/webhook, healthz/readyz
//   - static: serve frontend/dist in production with SPA fallback
package router

// Router is a placeholder for the chi mux and route registration.
type Router struct{}
