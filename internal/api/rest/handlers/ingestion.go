package handlers

import (
	"net/http"
	"time"

	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/service"
)

// IngestionHandler handles batch ingestion HTTP requests.
type IngestionHandler struct {
	ingestionService service.IngestionService
}

// NewIngestionHandler creates a new IngestionHandler.
func NewIngestionHandler(ingestionService service.IngestionService) *IngestionHandler {
	return &IngestionHandler{
		ingestionService: ingestionService,
	}
}

// BatchIngestRequest represents the request body for batch ingestion.
type BatchIngestRequest struct {
	Events []BatchEventRequest `json:"events"`
}

// BatchEventRequest represents a single event in a batch ingestion request.
type BatchEventRequest struct {
	Type      string         `json:"type"`
	ID        string         `json:"id,omitempty"`
	Timestamp *time.Time     `json:"timestamp,omitempty"`
	Body      map[string]any `json:"body"`
}

// BatchIngest handles POST /api/v1/events/batch.
func (h *IngestionHandler) BatchIngest(w http.ResponseWriter, r *http.Request) {
	var req BatchIngestRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	// Validate request
	if len(req.Events) == 0 {
		rest.ValidationError(w, "events array is required and cannot be empty")
		return
	}

	// Limit batch size to prevent abuse
	const maxBatchSize = 1000
	if len(req.Events) > maxBatchSize {
		rest.ValidationError(w, "batch size exceeds maximum of 1000 events")
		return
	}

	// Convert request to service input
	events := make([]service.BatchEventInput, len(req.Events))
	for i, event := range req.Events {
		events[i] = service.BatchEventInput{
			Type:      event.Type,
			ID:        event.ID,
			Timestamp: event.Timestamp,
			Body:      event.Body,
		}
	}

	input := service.BatchIngestInput{
		Events: events,
	}

	result, err := h.ingestionService.BatchIngest(r.Context(), input)
	if err != nil {
		rest.InternalError(w, "Failed to process batch")
		return
	}

	// Return the result
	response := map[string]any{
		"processed": result.Processed,
	}
	if len(result.Errors) > 0 {
		response["errors"] = result.Errors
	}

	rest.Success(w, response)
}
