package router

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/hunterdishner/sillplate/services/email"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	oauthGoogleStateCookie = "oauth_google_state"
	oauthGoogleNextCookie  = "oauth_google_next"
	oauthGoogleStateTTL    = 10 * time.Minute
)

type googleUserInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func (r *Router) googleOAuthConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     r.config.GoogleOAuthClientID,
		ClientSecret: r.config.GoogleOAuthClientSecret,
		RedirectURL:  r.config.GoogleOAuthRedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}
}

func (r *Router) handleGoogleAuthStart(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	state, err := randomURLSafeToken(24)
	if err != nil {
		log.Printf("auth google: state token: %v", err)
		http.Error(w, "failed to start login", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     oauthGoogleStateCookie,
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(oauthGoogleStateTTL.Seconds()),
		Expires:  time.Now().Add(oauthGoogleStateTTL),
	})

	next := sanitizeNextPath(req.URL.Query().Get("next"))
	if next != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     oauthGoogleNextCookie,
			Value:    next,
			Path:     "/",
			HttpOnly: true,
			Secure:   r.config.CookieSecure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int(oauthGoogleStateTTL.Seconds()),
			Expires:  time.Now().Add(oauthGoogleStateTTL),
		})
	}

	url := r.googleOAuthConfig().AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.SetAuthURLParam("prompt", "select_account"))
	http.Redirect(w, req, url, http.StatusFound)
}

func (r *Router) clearOAuthStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthGoogleStateCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   r.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (r *Router) readAndClearOAuthNextCookie(w http.ResponseWriter, req *http.Request) string {
	next := ""
	if cookie, err := req.Cookie(oauthGoogleNextCookie); err == nil {
		next = cookie.Value
	}
	http.SetCookie(w, &http.Cookie{
		Name:     oauthGoogleNextCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   r.config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	return next
}

func (r *Router) handleGoogleAuthCallback(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	q := req.URL.Query()
	if errParam := strings.TrimSpace(q.Get("error")); errParam != "" {
		log.Printf("auth google: provider error=%s desc=%s", errParam, q.Get("error_description"))
		r.clearOAuthStateCookie(w)
		r.readAndClearOAuthNextCookie(w, req)
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}

	stateCookie, err := req.Cookie(oauthGoogleStateCookie)
	if err != nil || stateCookie.Value == "" || stateCookie.Value != q.Get("state") {
		log.Printf("auth google: invalid oauth state")
		r.clearOAuthStateCookie(w)
		r.readAndClearOAuthNextCookie(w, req)
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}
	r.clearOAuthStateCookie(w)
	next := r.readAndClearOAuthNextCookie(w, req)

	code := q.Get("code")
	if code == "" {
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 20*time.Second)
	defer cancel()

	tok, err := r.googleOAuthConfig().Exchange(ctx, code)
	if err != nil {
		log.Printf("auth google: token exchange: %v", err)
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}
	if tok.AccessToken == "" {
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}

	gu, err := fetchGoogleUserInfo(ctx, tok.AccessToken)
	if err != nil {
		log.Printf("auth google: userinfo: %v", err)
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}
	if gu.Sub == "" || gu.Email == "" || !gu.EmailVerified {
		log.Printf("auth google: missing sub/email or email not verified")
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}

	normalizedEmail, err := email.NormalizeEmail(gu.Email)
	if err != nil {
		http.Redirect(w, req, joinUIBasePath(r.config.UIBaseURL, "/?error=auth_failed"), http.StatusSeeOther)
		return
	}

	user, created, err := r.db.UpsertUserByGoogleSub(ctx, gu.Sub, normalizedEmail, gu.Name, gu.Picture)
	if err != nil {
		log.Printf("auth google: UpsertUserByGoogleSub: %v", err)
		http.Error(w, "failed to persist user", http.StatusInternalServerError)
		return
	}

	if err := r.issueWebSession(ctx, w, user, created, normalizedEmail, gu.Name); err != nil {
		log.Printf("auth google: issueWebSession: %v", err)
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}

	r.redirectAfterLogin(w, req, next)
}

func fetchGoogleUserInfo(ctx context.Context, accessToken string) (*googleUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v3/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo status %d", resp.StatusCode)
	}

	var gu googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&gu); err != nil {
		return nil, err
	}
	return &gu, nil
}
