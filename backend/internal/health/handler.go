package health

import (
	"context"
	"net/http"
	"runtime"
	"time"

	"github.com/amu-muha/stockpilot/internal/cache"
	"github.com/amu-muha/stockpilot/internal/response"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Handler exposes health, liveness, readiness, and deep monitoring endpoints.
type Handler struct {
	pool  *pgxpool.Pool
	cache *cache.Client
}

// NewHandler creates a health Handler.
func NewHandler(pool *pgxpool.Pool, redisCache *cache.Client) *Handler {
	return &Handler{pool: pool, cache: redisCache}
}

func (h *Handler) Basic(w http.ResponseWriter, r *http.Request) {
	response.OK(w, "Service is healthy", map[string]string{
		"status":  "healthy",
		"service": "stockpilot-api",
		"version": "1.0.0",
	})
}

func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	response.OK(w, "Alive", map[string]string{"status": "alive"})
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "PostgreSQL is not ready")
		return
	}
	if h.cache != nil {
		if err := h.cache.Ping(ctx); err != nil {
			response.Error(w, http.StatusServiceUnavailable, "REDIS_UNAVAILABLE", "Redis is not ready")
			return
		}
	}
	response.OK(w, "Ready", map[string]string{"status": "ready"})
}

func (h *Handler) Deep(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	pgStatus := "connected"
	overall := "healthy"
	if err := h.pool.Ping(ctx); err != nil {
		pgStatus = "disconnected"
		overall = "degraded"
	}

	redisStatus := "not_configured"
	if h.cache != nil {
		if err := h.cache.Ping(ctx); err != nil {
			redisStatus = "disconnected"
			overall = "degraded"
		} else {
			redisStatus = "connected"
		}
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	response.OK(w, "Deep health check", map[string]any{
		"status": overall,
		"dependencies": map[string]string{
			"postgresql": pgStatus,
			"redis":      redisStatus,
		},
		"runtime": map[string]any{
			"goroutines":      runtime.NumGoroutine(),
			"memoryAllocated": mem.Alloc,
		},
	})
}
