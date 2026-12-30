package router

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/hunterdishner/sillplate/services/spaces"
)

type storagePresignBody struct {
	ContentType string `json:"content_type"`
}

type storagePresignResponse struct {
	ObjectKey  string            `json:"object_key"`
	PutURL     string            `json:"put_url"`
	PutHeaders map[string]string `json:"put_headers"`
}

func writeStorageUnavailable(w http.ResponseWriter) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "storage_unavailable"})
}

// POST /api/storage/presign-put  (requires auth)
func (r *Router) handleStoragePresignPut(w http.ResponseWriter, req *http.Request) {
	if r.spaces == nil {
		writeStorageUnavailable(w)
		return
	}
	user, ok := userFromContext(req.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body storagePresignBody
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	ct := strings.TrimSpace(body.ContentType)
	if _, err := spaces.ExtensionForContentType(ct); err != nil {
		http.Error(w, "unsupported content type", http.StatusBadRequest)
		return
	}
	key, err := r.spaces.NewUserObjectKey(user.ID, ct)
	if err != nil {
		log.Printf("storage presign: key: %v", err)
		http.Error(w, "failed to build object key", http.StatusInternalServerError)
		return
	}
	putURL, headers, err := r.spaces.PresignPut(req.Context(), key, ct)
	if err != nil {
		log.Printf("storage presign put: %v", err)
		http.Error(w, "failed to presign", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, storagePresignResponse{
		ObjectKey:  key,
		PutURL:     putURL,
		PutHeaders: headers,
	})
}

// GET /api/storage/get-url?key=...  (requires auth)
func (r *Router) handleStorageGetURL(w http.ResponseWriter, req *http.Request) {
	if r.spaces == nil {
		writeStorageUnavailable(w)
		return
	}
	user, ok := userFromContext(req.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	key := strings.TrimSpace(req.URL.Query().Get("key"))
	if key == "" || !r.spaces.KeyBelongsToUser(key, user.ID) {
		http.Error(w, "invalid key", http.StatusBadRequest)
		return
	}
	u, err := r.spaces.PresignGet(req.Context(), key)
	if err != nil {
		log.Printf("storage presign get: %v", err)
		http.Error(w, "failed to presign", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": u})
}
