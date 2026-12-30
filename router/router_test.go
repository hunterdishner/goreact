package router

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hunterdishner/sillplate/config"
)

type stubHealth struct {
	pingErr error
}

func (s stubHealth) Ping(_ context.Context) error {
	return s.pingErr
}

func testRouter(health healthChecker) *Router {
	return &Router{
		config: &config.Config{
			AppPort:     "9000",
			CORSOrigins: "http://localhost:5000",
		},
		health: health,
	}
}

func TestHandleHealthzReturnsOK(t *testing.T) {
	r := testRouter(stubHealth{})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	r.handleHealthz(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status field = %q, want ok", body["status"])
	}
}

func TestHandleReadyzReturnsReadyWhenDatabasePings(t *testing.T) {
	r := testRouter(stubHealth{})
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	r.handleReadyz(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestHandleReadyzReturnsNotReadyWhenDatabaseFails(t *testing.T) {
	r := testRouter(stubHealth{pingErr: errors.New("db down")})
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()

	r.handleReadyz(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestSecurityHeadersSetsBaselineHeaders(t *testing.T) {
	cfg := &config.Config{EnableHSTS: false}
	handler := SecurityHeadersForTest(cfg, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("expected X-Content-Type-Options header")
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("expected X-Frame-Options header")
	}
}
