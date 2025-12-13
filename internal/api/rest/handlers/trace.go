package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
)

// TraceHandler handles trace-related HTTP requests.
type TraceHandler struct {
	traceService service.TraceService
}

// NewTraceHandler creates a new TraceHandler.
func NewTraceHandler(traceService service.TraceService) *TraceHandler {
	return &TraceHandler{
		traceService: traceService,
	}
}

// CreateTraceRequest represents the request body for creating a trace.
type CreateTraceRequest struct {
	ProjectID string         `json:"project_id"`
	SessionID *string        `json:"session_id,omitempty"`
	UserID    *string        `json:"user_id,omitempty"`
	Name      string         `json:"name"`
	Input     map[string]any `json:"input,omitempty"`
	Output    map[string]any `json:"output,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Tags      []string       `json:"tags,omitempty"`
}

// UpdateTraceRequest represents the request body for updating a trace.
type UpdateTraceRequest struct {
	Name     *string        `json:"name,omitempty"`
	Output   map[string]any `json:"output,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
	Tags     []string       `json:"tags,omitempty"`
	Status   *string        `json:"status,omitempty"`
}

// Create handles POST /api/v1/traces.
func (h *TraceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateTraceRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateTraceInput{
		ProjectID: req.ProjectID,
		SessionID: req.SessionID,
		UserID:    req.UserID,
		Name:      req.Name,
		Input:     req.Input,
		Metadata:  req.Metadata,
		Tags:      req.Tags,
	}

	trace, err := h.traceService.Create(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, traceToResponse(trace))
}

// GetByID handles GET /api/v1/traces/:id.
func (h *TraceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	trace, err := h.traceService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, traceToResponse(trace))
}

// List handles GET /api/v1/traces.
func (h *TraceHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	input := service.TraceListInput{
		Limit:  50, // default
		Offset: 0,
	}

	// Set project_id filter if provided
	if projectID := query.Get("project_id"); projectID != "" {
		input.ProjectID = &projectID
	}

	// Parse pagination
	if limitStr := query.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			input.Limit = limit
		}
	}
	if offsetStr := query.Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			input.Offset = offset
		}
	}

	// Parse filters
	if sessionID := query.Get("session_id"); sessionID != "" {
		input.SessionID = &sessionID
	}
	if userID := query.Get("user_id"); userID != "" {
		input.UserID = &userID
	}
	if status := query.Get("status"); status != "" {
		s := domain.TraceStatus(status)
		input.Status = &s
	}
	if name := query.Get("name"); name != "" {
		input.Name = &name
	}

	result, err := h.traceService.List(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	traces := make([]map[string]any, len(result.Items))
	for i, trace := range result.Items {
		traces[i] = traceToResponse(trace)
	}

	rest.SuccessWithMeta(w, traces, result.TotalCount, result.Limit, result.Offset)
}

// Update handles PATCH /api/v1/traces/:id.
func (h *TraceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateTraceRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.UpdateTraceInput{
		Name:     req.Name,
		Output:   req.Output,
		Metadata: req.Metadata,
		Tags:     req.Tags,
	}

	if req.Status != nil {
		status := domain.TraceStatus(*req.Status)
		input.Status = &status
	}

	trace, err := h.traceService.Update(r.Context(), id, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, traceToResponse(trace))
}

// Delete handles DELETE /api/v1/traces/:id.
func (h *TraceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.traceService.Delete(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.NoContent(w)
}

// traceToResponse converts a domain trace to an API response.
func traceToResponse(trace *domain.Trace) map[string]any {
	response := map[string]any{
		"id":         trace.ID,
		"project_id": trace.ProjectID,
		"name":       trace.Name,
		"status":     trace.Status,
		"started_at": trace.StartedAt,
	}

	if trace.SessionID != nil {
		response["session_id"] = *trace.SessionID
	}
	if trace.UserID != nil {
		response["user_id"] = *trace.UserID
	}
	if trace.Input != nil {
		response["input"] = trace.Input
	}
	if trace.Output != nil {
		response["output"] = trace.Output
	}
	if trace.Metadata != nil {
		response["metadata"] = trace.Metadata
	}
	if len(trace.Tags) > 0 {
		response["tags"] = trace.Tags
	}
	if trace.EndedAt != nil {
		response["ended_at"] = *trace.EndedAt
	}

	return response
}

// handleServiceError converts service errors to HTTP responses.
func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrTraceNotFound),
		errors.Is(err, service.ErrObservationNotFound),
		errors.Is(err, service.ErrProjectNotFound),
		errors.Is(err, service.ErrScoreNotFound),
		errors.Is(err, service.ErrGraphExecutionNotFound),
		errors.Is(err, service.ErrAPIKeyNotFound):
		rest.NotFound(w, err.Error())
	case errors.Is(err, service.ErrNameRequired),
		errors.Is(err, service.ErrProjectIDRequired),
		errors.Is(err, service.ErrTraceIDRequired),
		errors.Is(err, service.ErrGraphNameRequired),
		errors.Is(err, service.ErrInvalidInput):
		rest.ValidationError(w, err.Error())
	case errors.Is(err, service.ErrUnauthorized):
		rest.Unauthorized(w, err.Error())
	default:
		rest.InternalError(w, "Internal server error")
	}
}
