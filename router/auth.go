package router

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/csrf"
	"github.com/hunterdishner/sillplate/db"
)

const (
	sessionCookieName = "session_token"
	sessionTTL        = 24 * time.Hour
)

type authStatusResponse struct {
	Authenticated bool     `json:"authenticated"`
	User          *db.User `json:"user,omitempty"`
}

func joinUIBasePath(base, path string) string {
	b := strings.TrimSuffix(strings.TrimSpace(base), "/")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return b + path
}

func sanitizeNextPath(next string) string {
	next = strings.TrimSpace(next)
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		return ""
	}
	return next
}

func (r *Router) issueWebSession(ctx context.Context, w http.ResponseWriter, user *db.User, created bool, welcomeEmail, welcomeDisplayName string) error {
	sessionToken, err := randomURLSafeToken(32)
	if err != nil {
		return err
	}

	hash := tokenHash(sessionToken)
	expiresAt := time.Now().Add(sessionTTL)
	if err := r.db.CreateSession(ctx, user.ID, hash, expiresAt); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   int(sessionTTL.Seconds()),
	})

	if created {
		go func() {
			displayName := strings.TrimSpace(welcomeDisplayName)
			if displayName == "" {
				displayName = welcomeEmail
			}
			if err := r.emailWorkflows.SendWelcomeEmail(welcomeEmail, displayName, r.config.UIBaseURL); err != nil {
				log.Printf("auth: failed to send welcome email: %v", err)
			}
		}()
	}

	return nil
}

func (r *Router) redirectAfterLogin(w http.ResponseWriter, req *http.Request, next string) {
	path := sanitizeNextPath(next)
	if path == "" {
		path = "/dashboard"
	}
	http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, path), http.StatusSeeOther)
}

func (r *Router) handleAuthStatus(w http.ResponseWriter, req *http.Request) {
	user, err := r.userFromRequest(req.Context(), req)
	if err != nil {
		if errors.Is(err, db.ErrSessionNotFound) {
			writeJSON(w, http.StatusOK, authStatusResponse{Authenticated: false})
			return
		}
		log.Printf("auth: GET /auth/status session load failed: %v", err)
		http.Error(w, "failed session check", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, authStatusResponse{Authenticated: true, User: user})
}

func (r *Router) handleMe(w http.ResponseWriter, req *http.Request) {
	user, ok := userFromContext(req.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (r *Router) handleAuthLogout(w http.ResponseWriter, req *http.Request) {
	cookie, err := req.Cookie(sessionCookieName)
	if err == nil && cookie.Value != "" {
		_ = r.db.DeleteSessionByTokenHash(req.Context(), tokenHash(cookie.Value))
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   r.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	writeJSON(w, http.StatusOK, map[string]bool{"success": true})
}

func (r *Router) userFromRequest(ctx context.Context, req *http.Request) (*db.User, error) {
	cookie, err := req.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return nil, db.ErrSessionNotFound
	}

	return r.db.UserBySessionTokenHash(ctx, tokenHash(cookie.Value))
}

func tokenHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func randomURLSafeToken(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (r *Router) handleCSRFToken(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"token": csrf.Token(req)})
}
