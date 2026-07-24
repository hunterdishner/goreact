package app

import (
	"github.com/hunterdishner/goreact/config"
	"github.com/hunterdishner/goreact/db"
	"github.com/hunterdishner/goreact/router"
)

// App holds wired dependencies for the goreact API server.
type App struct {
	Config *config.Config
	DB     *db.DB
	Router *router.Router
}

// New wires config, database, and router.
func New(cfg *config.Config, database *db.DB) *App {
	return &App{
		Config: cfg,
		DB:     database,
		Router: router.New(cfg, database),
	}
}

// Run starts the HTTP server.
func (a *App) Run() error {
	return a.Router.Start()
}
