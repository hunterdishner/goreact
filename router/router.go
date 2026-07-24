package router

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/hunterdishner/goreact/config"
	"github.com/hunterdishner/goreact/db"
)

type database interface {
	Ping(ctx context.Context) error
}

// Router serves HTTP routes for goreact.
type Router struct {
	chiRouter *chi.Mux
	port      string
	config    *config.Config
	db        database
}

// New builds the chi router with health endpoints and baseline middleware.
func New(cfg *config.Config, dbConn *db.DB) *Router {
	r := chi.NewRouter()

	router := &Router{
		chiRouter: r,
		port:      cfg.AppPort,
		config:    cfg,
		db:        dbConn,
	}

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins(),
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"X-CSRF-Token"},
		AllowCredentials: true,
	}))
	r.Use(router.securityHeaders)
	router.registerRoutes()

	return router
}

func (r *Router) registerRoutes() {
	r.chiRouter.Get("/healthz", r.handleHealthz)
	r.chiRouter.Get("/readyz", r.handleReadyz)
}

// Handler returns the root HTTP handler.
func (r *Router) Handler() http.Handler {
	return r.chiRouter
}

// Start listens on APP_PORT until the server stops.
func (r *Router) Start() error {
	fmt.Printf("goreact API listening on :%s\n", r.port)
	server := &http.Server{
		Addr:              ":" + r.port,
		Handler:           r.chiRouter,
		ReadTimeout:       30 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return server.ListenAndServe()
}
