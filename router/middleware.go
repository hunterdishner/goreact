package router

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/gorilla/csrf"
	"github.com/hunterdishner/sillplate/config"
	"github.com/hunterdishner/sillplate/db"
)

type authenticatedUserContextKey struct{}

type healthChecker interface {
	Ping(ctx context.Context) error
}

func (r *Router) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user, err := r.userFromRequest(req.Context(), req)
		if err != nil {
			if errors.Is(err, db.ErrSessionNotFound) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.Error(w, "failed to load user", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(req.Context(), authenticatedUserContextKey{}, user)
		next.ServeHTTP(w, req.WithContext(ctx))
	})
}

func userFromContext(ctx context.Context) (*db.User, bool) {
	user, ok := ctx.Value(authenticatedUserContextKey{}).(*db.User)
	return user, ok
}

func (r *Router) csrfProtection(next http.Handler) http.Handler {
	uiHost := r.config.UIBaseURL
	if parsed, err := url.Parse(r.config.UIBaseURL); err == nil && parsed.Host != "" {
		uiHost = parsed.Host
	}

	csrfMiddleware := csrf.Protect(
		[]byte(r.config.SessionSecret),
		csrf.Secure(r.config.CookieSecure),
		csrf.SameSite(csrf.SameSiteLaxMode),
		csrf.Path("/"),
		csrf.RequestHeader("X-CSRF-Token"),
		csrf.TrustedOrigins([]string{uiHost}),
		csrf.ErrorHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "invalid csrf token", http.StatusForbidden)
		})),
	)

	protected := csrfMiddleware(next)

	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/stripe/webhook" {
			next.ServeHTTP(w, req)
			return
		}
		protected.ServeHTTP(w, req)
	})
}

func (r *Router) csrfTokenHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if token := csrf.Token(req); token != "" {
			w.Header().Set("X-CSRF-Token", token)
		}
		next.ServeHTTP(w, req)
	})
}

func (r *Router) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		if r.config.EnableHSTS {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		if csp := strings.TrimSpace(r.config.CSPHeader); csp != "" {
			w.Header().Set("Content-Security-Policy", csp)
		}

		next.ServeHTTP(w, req)
	})
}

// SecurityHeadersForTest exposes security header middleware for tests.
func SecurityHeadersForTest(cfg *config.Config, next http.Handler) http.Handler {
	r := &Router{config: cfg}
	return r.securityHeaders(next)
}
