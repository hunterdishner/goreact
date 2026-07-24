// Package app wires config, database, services, and the HTTP router.
//
// Intended startup flow (not wired in this layout prototype):
//   1. config.Load from environment
//   2. db.New — PostgreSQL pool
//   3. services/email — Resend or mock
//   4. services/spaces — optional S3 client
//   5. router.New — chi mux, auth, billing, static SPA
//   6. Listen on APP_PORT
package app

import (
	"github.com/hunterdishner/goreact/config"
	"github.com/hunterdishner/goreact/db"
	"github.com/hunterdishner/goreact/router"
)

// App holds the wired dependencies for the goreact API server.
type App struct {
	Config *config.Config
	DB     *db.DB
	Router *router.Router
}

// New is a stub constructor; full wiring lands in follow-up PRs.
func New(cfg *config.Config, database *db.DB) *App {
	return &App{
		Config: cfg,
		DB:     database,
		Router: &router.Router{},
	}
}
