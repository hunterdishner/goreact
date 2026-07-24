package router

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// detectUIBuildDir finds the Vite build output directory if it exists.
func detectUIBuildDir() string {
	candidates := []string{
		"frontend/dist",
		"dist",
	}

	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}

	return ""
}

// serveUIDistAsset serves a file from the Vite dist output (e.g. hashed .js / .css) if it exists.
func (r *Router) serveUIDistAsset(w http.ResponseWriter, req *http.Request, urlPath string) bool {
	if r.uiDistDir == "" {
		return false
	}
	rel := strings.TrimPrefix(filepath.ToSlash(urlPath), "/")
	if rel == "" || rel == "." {
		return false
	}
	assetPath := filepath.Join(r.uiDistDir, filepath.FromSlash(rel))
	root := filepath.Clean(r.uiDistDir)
	cleaned := filepath.Clean(assetPath)
	if cleaned != root && !strings.HasPrefix(cleaned, root+string(os.PathSeparator)) {
		return false
	}
	info, err := os.Stat(assetPath)
	if err != nil || info.IsDir() {
		return false
	}
	http.ServeFile(w, req, assetPath)
	return true
}

func isBackendRoute(path string) bool {
	return path == "/healthz" ||
		path == "/readyz" ||
		path == "/api" ||
		path == "/auth" ||
		path == "/stripe" ||
		strings.HasPrefix(path, "/api/") ||
		strings.HasPrefix(path, "/auth/") ||
		strings.HasPrefix(path, "/stripe/")
}

func (r *Router) serveUISPA(w http.ResponseWriter, req *http.Request) {
	if r.uiDistDir == "" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("welcome"))
		return
	}

	indexPath := filepath.Join(r.uiDistDir, "index.html")

	requestPath := filepath.Clean(req.URL.Path)
	if requestPath == "/" {
		http.ServeFile(w, req, indexPath)
		return
	}

	assetPath := filepath.Join(r.uiDistDir, strings.TrimPrefix(requestPath, "/"))
	if info, err := os.Stat(assetPath); err == nil && !info.IsDir() {
		http.ServeFile(w, req, assetPath)
		return
	}

	http.ServeFile(w, req, indexPath)
}

func (r *Router) handleNotFound(w http.ResponseWriter, req *http.Request) {
	if isBackendRoute(req.URL.Path) {
		http.NotFound(w, req)
		return
	}

	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		http.NotFound(w, req)
		return
	}

	cleanPath := filepath.Clean(req.URL.Path)

	if ext := filepath.Ext(cleanPath); ext != "" {
		if r.serveUIDistAsset(w, req, req.URL.Path) {
			return
		}
		http.NotFound(w, req)
		return
	}

	accept := req.Header.Get("Accept")
	if accept != "" && !strings.Contains(accept, "text/html") && !strings.Contains(accept, "*/*") {
		http.NotFound(w, req)
		return
	}

	r.serveUISPA(w, req)
}

func logUIBuildDir(uiDistDir string) {
	if uiDistDir != "" {
		log.Printf("serving UI from %s", uiDistDir)
		return
	}
	log.Print("UI build directory not found; static file serving disabled (API-only mode)")
}
