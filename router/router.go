package router

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/hunterdishner/sillplate/config"
	"github.com/hunterdishner/sillplate/db"
	"github.com/hunterdishner/sillplate/services"
	"github.com/hunterdishner/sillplate/services/spaces"
	"github.com/stripe/stripe-go/v82"
)

// Router serves HTTP routes for sillplate.
type Router struct {
	chiRouter      *chi.Mux
	port           string
	config         *config.Config
	db             *db.DB
	health         healthChecker
	emailWorkflows *services.EmailWorkflows
	stripePrices   *stripePriceCache
	spaces         *spaces.Client
	uiDistDir      string
}

// New builds the chi router with health endpoints and baseline middleware.
func New(cfg *config.Config, dbConn *db.DB, emailWorkflows *services.EmailWorkflows, sp *spaces.Client) *Router {
	r := chi.NewRouter()

	stripe.Key = cfg.StripeSecretKey

	uiDistDir := detectUIBuildDir()
	logUIBuildDir(uiDistDir)

	router := &Router{
		chiRouter:      r,
		port:           cfg.AppPort,
		config:         cfg,
		db:             dbConn,
		health:         dbConn,
		emailWorkflows: emailWorkflows,
		stripePrices:   newStripePriceCache(cfg, defaultStripePriceCacheTTL),
		spaces:         sp,
		uiDistDir:      uiDistDir,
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
	r.Use(router.csrfProtection)
	r.Use(router.csrfTokenHeader)
	router.registerRoutes()

	return router
}

func (r *Router) registerRoutes() {
	r.chiRouter.Get("/healthz", r.handleHealthz)
	r.chiRouter.Get("/readyz", r.handleReadyz)

	r.chiRouter.Get("/auth/csrf-token", r.handleCSRFToken)
	r.chiRouter.Get("/auth/status", r.handleAuthStatus)
	r.chiRouter.Post("/auth/logout", r.handleAuthLogout)
	r.chiRouter.Get("/auth/google", r.handleGoogleAuthStart)
	r.chiRouter.Get("/auth/google/callback", r.handleGoogleAuthCallback)
	r.chiRouter.Post("/auth/magic-link", r.handleMagicLinkRequest)
	r.chiRouter.Get("/auth/magic-link/verify", r.handleMagicLinkVerify)

	r.chiRouter.Group(func(chiRouter chi.Router) {
		chiRouter.Use(r.requireAuth)
		chiRouter.Get("/api/me", r.handleMe)
		chiRouter.Post("/stripe/create-checkout-session", r.handleCreateCheckoutSession)
		chiRouter.Post("/stripe/create-portal-session", r.handleCreatePortalSession)
		chiRouter.Post("/stripe/sync-subscription", r.handleSyncSubscription)
		chiRouter.Get("/stripe/subscription-status", r.handleSubscriptionStatus)
		chiRouter.Post("/api/storage/presign-put", r.handleStoragePresignPut)
		chiRouter.Get("/api/storage/get-url", r.handleStorageGetURL)
	})

	r.chiRouter.Get("/stripe/config", r.handleStripeConfig)
	r.chiRouter.Post("/stripe/webhook", r.handleStripeWebhook)

	r.chiRouter.NotFound(r.handleNotFound)
}

// Handler returns the root HTTP handler.
func (r *Router) Handler() http.Handler {
	return r.chiRouter
}

// Start listens on APP_PORT until the server stops.
func (r *Router) Start() error {
	go r.cleanupExpiredSessions()

	fmt.Printf("sillplate API listening on :%s\n", r.port)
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

func (r *Router) cleanupExpiredSessions() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		ctx := context.Background()
		if err := r.db.DeleteExpiredSessions(ctx); err != nil {
			log.Printf("session cleanup error: %v", err)
		}
		if n, err := r.db.DeleteExpiredMagicLinkTokens(ctx); err != nil {
			log.Printf("magic link token cleanup error: %v", err)
		} else if n > 0 {
			log.Printf("magic link token cleanup: deleted %d row(s)", n)
		}
	}
}
