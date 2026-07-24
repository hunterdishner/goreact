package router

import (
	"net/http"
	"strings"

	"github.com/hunterdishner/goreact/config"
)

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
