package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hunterdishner/sillplate/db"
)

func TestStorageUnavailableWhenNotConfigured(t *testing.T) {
	r := &Router{spaces: nil}
	user := &db.User{ID: 1}
	ctx := context.WithValue(context.Background(), authenticatedUserContextKey{}, user)

	t.Run("presign-put", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/storage/presign-put", strings.NewReader(`{"content_type":"image/jpeg"}`))
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()

		r.handleStoragePresignPut(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("content-type = %q, want application/json", ct)
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["error"] != "storage_unavailable" {
			t.Fatalf("error = %q, want storage_unavailable", body["error"])
		}
	})

	t.Run("get-url", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/storage/get-url?key=dev/users/1/00000000-0000-0000-0000-000000000001.jpg", nil)
		req = req.WithContext(ctx)
		rec := httptest.NewRecorder()

		r.handleStorageGetURL(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Fatalf("content-type = %q, want application/json", ct)
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["error"] != "storage_unavailable" {
			t.Fatalf("error = %q, want storage_unavailable", body["error"])
		}
	})
}
