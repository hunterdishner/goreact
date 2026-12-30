package app

import (
	"log"

	"github.com/hunterdishner/sillplate/config"
	"github.com/hunterdishner/sillplate/db"
	"github.com/hunterdishner/sillplate/router"
	"github.com/hunterdishner/sillplate/services"
	"github.com/hunterdishner/sillplate/services/email"
	"github.com/hunterdishner/sillplate/services/spaces"
)

// App holds wired dependencies for the sillplate API server.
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

	spClient, err := spaces.New(cfg)
	if err != nil {
		log.Fatalf("spaces client: %v", err)
	}
	if spClient == nil {
		log.Println("storage: disabled (SPACES_* not fully set)")
	}

	return &App{
		Config:         cfg,
		DB:             database,
		EmailService:   emailService,
		EmailWorkflows: emailWorkflows,
		Router:         router.New(cfg, database, emailWorkflows, spClient),
	}
}

// Run starts the HTTP server.
func (a *App) Run() error {
	return a.Router.Start()
}
