package app

import (
	"github.com/hunterdishner/goreact/config"
	"github.com/hunterdishner/goreact/db"
	"github.com/hunterdishner/goreact/router"
	"github.com/hunterdishner/goreact/services"
	"github.com/hunterdishner/goreact/services/email"
)

// App holds wired dependencies for the goreact API server.
type App struct {
	Config         *config.Config
	DB             *db.DB
	Router         *router.Router
	EmailService   email.Service
	EmailWorkflows *services.EmailWorkflows
}

// New wires config, database, and router.
func New(cfg *config.Config, database *db.DB) *App {
	var emailService email.Service
	if cfg.ResendAPIKey != "" {
		emailService = email.NewResend(cfg.ResendAPIKey, cfg.ResendFromEmail)
	} else {
		emailService = email.NewMock()
	}

	emailWorkflows := services.NewEmailWorkflows(emailService)

	return &App{
		Config:         cfg,
		DB:             database,
		EmailService:   emailService,
		EmailWorkflows: emailWorkflows,
		Router:         router.New(cfg, database, emailWorkflows),
	}
}

// Run starts the HTTP server.
func (a *App) Run() error {
	return a.Router.Start()
}
