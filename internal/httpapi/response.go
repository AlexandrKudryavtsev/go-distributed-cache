package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/service"
)

func writeJSON(w http.ResponseWriter, data any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, message string, code int) {
	writeJSON(w, errorRequest{Message: message}, code)
}

func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var ownerErr service.KeyOwnedByAnotherNodeError

	switch {
	case errors.As(err, &ownerErr):
		owner := ownerErr.Owner
		location := owner.URL + r.URL.RequestURI()
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusTemporaryRedirect)

	case errors.Is(err, service.ErrCacheItemNotFound):
		writeError(w, "cache missed", http.StatusNotFound)
	case errors.Is(err, service.ErrCacheItemNotStored):
		writeError(w, "cache not stored", http.StatusInsufficientStorage)
	case errors.Is(err, service.ErrOwnerNotFound):
		writeError(w, "owner not found", http.StatusServiceUnavailable)
	default:
		writeError(w, "internal error", http.StatusInternalServerError)
	}
}
