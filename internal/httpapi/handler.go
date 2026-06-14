package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlexandrKudryavtsev/go-distributed-cache/internal/cache"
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
	mux.HandleFunc("PUT /cache/{key}", h.set(h.service.Set))
	mux.HandleFunc("GET /cache/{key}", h.get(h.service.Get))
	mux.HandleFunc("DELETE /cache/{key}", h.delete(h.service.Delete))

	mux.HandleFunc("PUT /internal/cache/{key}", h.set(h.service.SetLocal))
	mux.HandleFunc("GET /internal/cache/{key}", h.get(h.service.GetLocal))
	mux.HandleFunc("DELETE /internal/cache/{key}", h.delete(h.service.DeleteLocal))

	mux.HandleFunc("GET /stats", h.stats)
	mux.HandleFunc("GET /health", h.health)
}

type setCache func(context.Context, string, string, time.Duration) (cache.Item, error)

func (h *Handler) set(method setCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		item, err := method(r.Context(), key, req.Value, time.Duration(req.TTLSeconds)*time.Second)

		if err != nil {
			writeServiceError(w, r, err)
			return
		}

		writeJSON(w, toCacheItemResponse(item), http.StatusOK)
	}
}

type getCache func(context.Context, string) (cache.Item, error)

func (h *Handler) get(method getCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")

		if key == "" {
			writeError(w, "bad request", http.StatusBadRequest)
			return
		}

		item, err := method(r.Context(), key)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}

		writeJSON(w, toCacheItemResponse(item), http.StatusOK)
	}
}

type deleteCache func(context.Context, string) (bool, error)

func (h *Handler) delete(method deleteCache) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		if key == "" {
			writeError(w, "bad request", http.StatusBadRequest)
			return
		}

		ok, err := method(r.Context(), key)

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
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	stats := h.service.Stats(r.Context())

	writeJSON(w, stats, http.StatusOK)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
