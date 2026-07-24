package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestIsBackendRoute(t *testing.T) {
	t.Parallel()

	backend := []string{
		"/healthz",
		"/readyz",
		"/api",
		"/api/me",
		"/auth",
		"/auth/status",
		"/auth/google/callback",
		"/stripe",
		"/stripe/config",
		"/stripe/webhook",
	}
	for _, path := range backend {
		if !isBackendRoute(path) {
			t.Fatalf("expected backend route for %q", path)
		}
	}

	spa := []string{
		"/",
		"/dashboard",
		"/settings/billing",
	}
	for _, path := range spa {
		if isBackendRoute(path) {
			t.Fatalf("expected SPA route for %q", path)
		}
	}
}

func TestHandleNotFound_servesSPAForDeepLink(t *testing.T) {
	dir := t.TempDir()
	indexHTML := "<!doctype html><html><body>spa</body></html>"
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(indexHTML), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}

	r := &Router{uiDistDir: dir}
	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	req.Header.Set("Accept", "text/html")
	rec := httptest.NewRecorder()

	r.handleNotFound(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); body != indexHTML {
		t.Fatalf("body = %q, want %q", body, indexHTML)
	}
}

func TestHandleNotFound_backendRouteReturns404(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatalf("write index.html: %v", err)
	}

	r := &Router{uiDistDir: dir}
	req := httptest.NewRequest(http.MethodGet, "/api/missing", nil)
	rec := httptest.NewRecorder()

	r.handleNotFound(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestHandleNotFound_servesDistAsset(t *testing.T) {
	dir := t.TempDir()
	asset := "console.log('ok')"
	if err := os.WriteFile(filepath.Join(dir, "assets.js"), []byte(asset), 0o644); err != nil {
		t.Fatalf("write asset: %v", err)
	}

	r := &Router{uiDistDir: dir}
	req := httptest.NewRequest(http.MethodGet, "/assets.js", nil)
	rec := httptest.NewRecorder()

	r.handleNotFound(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); body != asset {
		t.Fatalf("body = %q, want %q", body, asset)
	}
}

func TestDetectUIBuildDir_prefersFrontendDist(t *testing.T) {
	dir := t.TempDir()
	frontendDist := filepath.Join(dir, "frontend", "dist")
	if err := os.MkdirAll(frontendDist, 0o755); err != nil {
		t.Fatalf("mkdir frontend/dist: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "dist"), 0o755); err != nil {
		t.Fatalf("mkdir dist: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Chdir(dir)
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	got := detectUIBuildDir()
	want := "frontend/dist"
	if got != want {
		t.Fatalf("detectUIBuildDir() = %q, want %q", got, want)
	}
}
