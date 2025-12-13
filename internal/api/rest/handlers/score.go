package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
)

// ScoreHandler handles score-related HTTP requests.
type ScoreHandler struct {
	scoreService service.ScoreService
}

// NewScoreHandler creates a new ScoreHandler.
func NewScoreHandler(scoreService service.ScoreService) *ScoreHandler {
	return &ScoreHandler{
		scoreService: scoreService,
	}
}

// CreateScoreRequest represents the request body for creating a score.
type CreateScoreRequest struct {
	TraceID       *string               `json:"trace_id,omitempty"`
	ObservationID *string               `json:"observation_id,omitempty"`
	Name          string                `json:"name"`
	Value         any                   `json:"value"`
	ValueType     domain.ScoreValueType `json:"value_type,omitempty"`
	Source        domain.ScoreSource    `json:"source,omitempty"`
	Comment       *string               `json:"comment,omitempty"`
}

// Create handles POST /api/v1/scores.
func (h *ScoreHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateScoreRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateScoreInput{
		TraceID:       req.TraceID,
		ObservationID: req.ObservationID,
		Name:          req.Name,
		Value:         req.Value,
		ValueType:     req.ValueType,
		Source:        req.Source,
		Comment:       req.Comment,
	}

	score, err := h.scoreService.Create(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, scoreToResponse(score))
}

// GetByID handles GET /api/v1/scores/:id.
func (h *ScoreHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	score, err := h.scoreService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, scoreToResponse(score))
}

// GetByTraceID handles GET /api/v1/traces/:traceId/scores.
func (h *ScoreHandler) GetByTraceID(w http.ResponseWriter, r *http.Request) {
	traceID := chi.URLParam(r, "traceId")

	scores, err := h.scoreService.GetByTraceID(r.Context(), traceID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	result := make([]map[string]any, len(scores))
	for i, score := range scores {
		result[i] = scoreToResponse(score)
	}

	rest.Success(w, result)
}

// UpdateScoreRequest represents the request body for updating a score.
type UpdateScoreRequest struct {
	Value   any     `json:"value,omitempty"`
	Comment *string `json:"comment,omitempty"`
}

// Update handles PATCH /api/v1/scores/:id.
func (h *ScoreHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateScoreRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.UpdateScoreInput{
		Value:   req.Value,
		Comment: req.Comment,
	}

	score, err := h.scoreService.Update(r.Context(), id, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, scoreToResponse(score))
}

// Delete handles DELETE /api/v1/scores/:id.
func (h *ScoreHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.scoreService.Delete(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.NoContent(w)
}

func scoreToResponse(score *domain.Score) map[string]any {
	response := map[string]any{
		"id":   score.ID,
		"name": score.Name,
	}

	if score.TraceID != nil {
		response["trace_id"] = *score.TraceID
	}
	if score.ObservationID != nil {
		response["observation_id"] = *score.ObservationID
	}
	if score.Value != nil {
		response["value"] = score.Value
	}
	if score.ValueType != "" {
		response["value_type"] = score.ValueType
	}
	if score.Source != "" {
		response["source"] = score.Source
	}
	if score.Comment != nil {
		response["comment"] = *score.Comment
	}

	return response
}
