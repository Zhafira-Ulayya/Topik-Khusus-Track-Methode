package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/tracker"
)

// HealthHandler handles the health check endpoint.
type HealthHandler struct {
	redisClient *redis.Client
	tracker     *tracker.Tracker
}

// NewHealthHandler returns a new HealthHandler.
func NewHealthHandler(rc *redis.Client, t *tracker.Tracker) *HealthHandler {
	return &HealthHandler{redisClient: rc, tracker: t}
}

// Check handles GET /health.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := "healthy"
	httpStatus := http.StatusOK
	redisStatus := "connected"

	if err := h.redisClient.Ping(ctx).Err(); err != nil {
		status = "unhealthy"
		httpStatus = http.StatusServiceUnavailable
		redisStatus = "disconnected: " + err.Error()
	}

	data := map[string]interface{}{
		"status":    status,
		"redis":     redisStatus,
		"timestamp": time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(models.NewSuccessResponse(status, data))
}

// GetTracking handles GET /tracking and returns recent tracking entries.
func (h *HealthHandler) GetTracking(w http.ResponseWriter, r *http.Request) {
	entries, err := h.tracker.GetRecent(r.Context(), 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError,
			models.NewErrorResponse("failed to fetch tracking data", err.Error()))
		return
	}

	writeJSON(w, http.StatusOK,
		models.NewSuccessResponse("tracking entries retrieved", entries))
}
