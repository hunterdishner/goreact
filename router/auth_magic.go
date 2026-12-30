package router

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hunterdishner/sillplate/services/email"
	"github.com/jackc/pgx/v5"
)

const magicLinkTokenTTL = time.Hour

type magicLinkRequestBody struct {
	Email string `json:"email"`
	Next  string `json:"next,omitempty"`
}

func (r *Router) handleMagicLinkRequest(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body magicLinkRequestBody
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	normalizedEmail, err := email.NormalizeEmail(strings.TrimSpace(body.Email))
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	ctx := req.Context()
	user, created, err := r.db.FindOrCreateUserByEmail(ctx, normalizedEmail)
	if err != nil {
		log.Printf("auth magic-link: FindOrCreateUserByEmail: %v", err)
		http.Error(w, "failed to process request", http.StatusInternalServerError)
		return
	}

	rawToken, err := randomURLSafeToken(32)
	if err != nil {
		log.Printf("auth magic-link: token: %v", err)
		http.Error(w, "failed to process request", http.StatusInternalServerError)
		return
	}

	th := tokenHash(rawToken)
	expiresAt := time.Now().Add(magicLinkTokenTTL)
	if err := r.db.InsertMagicLinkToken(ctx, user.ID, th, expiresAt, created); err != nil {
		log.Printf("auth magic-link: InsertMagicLinkToken: %v", err)
		http.Error(w, "failed to process request", http.StatusInternalServerError)
		return
	}

	base := strings.TrimSuffix(strings.TrimSpace(r.config.AppBaseURL), "/")
	verifyURL := base + "/auth/magic-link/verify?token=" + url.QueryEscape(rawToken)
	if next := sanitizeNextPath(body.Next); next != "" {
		verifyURL += "&next=" + url.QueryEscape(next)
	}
	if err := r.emailWorkflows.SendMagicLinkEmail(normalizedEmail, verifyURL, r.config.UIBaseURL); err != nil {
		log.Printf("auth magic-link: SendMagicLinkEmail: %v", err)
		http.Error(w, "failed to send email", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (r *Router) handleMagicLinkVerify(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	raw := strings.TrimSpace(req.URL.Query().Get("token"))
	if raw == "" {
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=invalid_link"), http.StatusSeeOther)
		return
	}
	next := sanitizeNextPath(req.URL.Query().Get("next"))

	ctx := req.Context()
	res, err := r.db.ConsumeMagicLinkToken(ctx, tokenHash(raw))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=invalid_link"), http.StatusSeeOther)
			return
		}
		log.Printf("auth magic-link verify: ConsumeMagicLinkToken: %v", err)
		http.Error(w, "failed to verify link", http.StatusInternalServerError)
		return
	}

	user, err := r.db.GetUserByID(ctx, res.UserID)
	if err != nil || user == nil {
		log.Printf("auth magic-link verify: GetUserByID: %v", err)
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=invalid_link"), http.StatusSeeOther)
		return
	}

	welcomeName := strings.TrimSpace(user.Name)
	if err := r.issueWebSession(ctx, w, user, res.SendWelcome, user.Email, welcomeName); err != nil {
		log.Printf("auth magic-link verify: issueWebSession: %v", err)
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}

	r.redirectAfterLogin(w, req, next)
}
