package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
)

// ObservationHandler handles observation-related HTTP requests.
type ObservationHandler struct {
	observationService service.ObservationService
}

// NewObservationHandler creates a new ObservationHandler.
func NewObservationHandler(observationService service.ObservationService) *ObservationHandler {
	return &ObservationHandler{
		observationService: observationService,
	}
}

// CreateObservationRequest represents the request body for creating an observation.
type CreateObservationRequest struct {
	TraceID   string                  `json:"trace_id"`
	ParentID  *string                 `json:"parent_id,omitempty"`
	Type      domain.ObservationType  `json:"type"`
	Name      string                  `json:"name"`
	Level     domain.ObservationLevel `json:"level,omitempty"`
	Input     map[string]any          `json:"input,omitempty"`
	Output    map[string]any          `json:"output,omitempty"`
	Metadata  map[string]any          `json:"metadata,omitempty"`
	StartedAt *time.Time              `json:"started_at,omitempty"`
	EndedAt   *time.Time              `json:"ended_at,omitempty"`
	Model     *string                 `json:"model,omitempty"`
	GraphNode *string                 `json:"graph_node,omitempty"`
}

// UpdateObservationRequest represents the request body for updating an observation.
type UpdateObservationRequest struct {
	Output   map[string]any `json:"output,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
	EndedAt  *time.Time     `json:"ended_at,omitempty"`
}

// Create handles POST /api/v1/observations.
func (h *ObservationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateObservationRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateObservationInput{
		TraceID:   req.TraceID,
		ParentID:  req.ParentID,
		Type:      req.Type,
		Name:      req.Name,
		Level:     req.Level,
		Input:     req.Input,
		Output:    req.Output,
		Metadata:  req.Metadata,
		StartedAt: req.StartedAt,
		EndedAt:   req.EndedAt,
		Model:     req.Model,
		GraphNode: req.GraphNode,
	}

	obs, err := h.observationService.Create(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, observationToResponse(obs))
}

// GetByID handles GET /api/v1/observations/:id.
func (h *ObservationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	obs, err := h.observationService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, observationToResponse(obs))
}

// GetByTraceID handles GET /api/v1/traces/:traceId/observations.
func (h *ObservationHandler) GetByTraceID(w http.ResponseWriter, r *http.Request) {
	traceID := chi.URLParam(r, "traceId")

	observations, err := h.observationService.GetByTraceID(r.Context(), traceID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	result := make([]map[string]any, len(observations))
	for i, obs := range observations {
		result[i] = observationToResponse(obs)
	}

	rest.Success(w, result)
}

// Update handles PATCH /api/v1/observations/:id.
func (h *ObservationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateObservationRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.UpdateObservationInput{
		Output:   req.Output,
		Metadata: req.Metadata,
		EndedAt:  req.EndedAt,
	}

	obs, err := h.observationService.Update(r.Context(), id, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, observationToResponse(obs))
}

// Delete handles DELETE /api/v1/observations/:id.
func (h *ObservationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.observationService.Delete(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.NoContent(w)
}

func observationToResponse(obs *domain.Observation) map[string]any {
	response := map[string]any{
		"id":       obs.ID,
		"trace_id": obs.TraceID,
		"type":     obs.Type,
		"name":     obs.Name,
	}

	if obs.ParentID != nil {
		response["parent_id"] = *obs.ParentID
	}
	if obs.Level != "" {
		response["level"] = obs.Level
	}
	if obs.Input != nil {
		response["input"] = obs.Input
	}
	if obs.Output != nil {
		response["output"] = obs.Output
	}
	if obs.Metadata != nil {
		response["metadata"] = obs.Metadata
	}
	if !obs.StartedAt.IsZero() {
		response["started_at"] = obs.StartedAt
	}
	if obs.EndedAt != nil {
		response["ended_at"] = *obs.EndedAt
	}

	return response
}
