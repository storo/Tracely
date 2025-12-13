package handlers

import (
	"net/http"
	"sync/atomic"

	"github.com/storo/tracely/internal/api/rest"
)

// HealthHandler handles health check endpoints.
type HealthHandler struct {
	ready int32 // atomic boolean
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler() *HealthHandler {
	h := &HealthHandler{}
	h.SetReady(true) // Default to ready
	return h
}

// Health handles GET /health - liveness check.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	rest.Success(w, map[string]string{
		"status": "healthy",
	})
}

// Ping handles GET /ping - simple ping/pong check.
func (h *HealthHandler) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("pong"))
}

// Ready handles GET /ready - readiness check.
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	if h.IsReady() {
		rest.Success(w, map[string]string{
			"status": "ready",
		})
		return
	}

	rest.JSON(w, http.StatusServiceUnavailable, rest.Response{
		Data: map[string]string{
			"status": "not ready",
		},
	})
}

// SetReady sets the readiness state.
func (h *HealthHandler) SetReady(ready bool) {
	var val int32
	if ready {
		val = 1
	}
	atomic.StoreInt32(&h.ready, val)
}

// IsReady returns the current readiness state.
func (h *HealthHandler) IsReady() bool {
	return atomic.LoadInt32(&h.ready) == 1
}
