package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/service"
)

type Handler struct {
	service *service.CacheService
}

func New(service *service.CacheService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("PUT /cache/{key}", h.set)
	mux.HandleFunc("GET /cache/{key}", h.getCache)
	mux.HandleFunc("DELETE /cache/{key}", h.deleteCache)
	mux.HandleFunc("GET /stats", h.stats)
	mux.HandleFunc("GET /health", h.health)
}

func (h *Handler) set(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if key == "" {
		writeError(w, "bad request", http.StatusBadRequest)
		return
	}

	var req cacheRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "invalid body", http.StatusBadRequest)
		return
	}
	if req.TTLSeconds < 0 {
		writeError(w, "invalid ttlSeconds", http.StatusBadRequest)
		return
	}

	item, err := h.service.Set(r.Context(), key, req.Value, time.Duration(req.TTLSeconds)*time.Second)

	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	writeJSON(w, toCacheItemResponse(item), http.StatusOK)
}

func (h *Handler) getCache(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if key == "" {
		writeError(w, "bad request", http.StatusBadRequest)
		return
	}

	item, err := h.service.Get(r.Context(), key)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	writeJSON(w, toCacheItemResponse(item), http.StatusOK)
}

func (h *Handler) deleteCache(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if key == "" {
		writeError(w, "bad request", http.StatusBadRequest)
		return
	}

	ok, err := h.service.Delete(r.Context(), key)

	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	if !ok {
		writeError(w, "cache missed", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	stats := h.service.Stats(r.Context())

	writeJSON(w, stats, http.StatusOK)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
