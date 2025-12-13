package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
)

// GraphHandler handles graph execution-related HTTP requests.
type GraphHandler struct {
	graphService service.GraphService
}

// NewGraphHandler creates a new GraphHandler.
func NewGraphHandler(graphService service.GraphService) *GraphHandler {
	return &GraphHandler{
		graphService: graphService,
	}
}

// CreateGraphRequest represents the request body for creating a graph execution.
type CreateGraphRequest struct {
	TraceID         string         `json:"trace_id"`
	GraphName       string         `json:"graph_name"`
	ThreadID        string         `json:"thread_id"`
	GraphDefinition map[string]any `json:"graph_definition,omitempty"`
	InitialState    map[string]any `json:"initial_state,omitempty"`
}

// CheckpointRequest represents the request body for creating a checkpoint.
type CheckpointRequest struct {
	ThreadID   string         `json:"thread_id"`
	StepNumber int            `json:"step_number"`
	State      map[string]any `json:"state"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	ParentID   *string        `json:"parent_id,omitempty"`
}

// NodeExecutionRequest represents the request body for adding a node execution.
type NodeExecutionRequest struct {
	NodeName    string              `json:"node_name"`
	InputState  map[string]any      `json:"input_state,omitempty"`
	OutputState map[string]any      `json:"output_state,omitempty"`
	StateDeltas []domain.StateDelta `json:"state_deltas,omitempty"`
	StartedAt   *time.Time          `json:"started_at,omitempty"`
	EndedAt     *time.Time          `json:"ended_at,omitempty"`
	Error       *string             `json:"error,omitempty"`
}

// Create handles POST /api/v1/graph-executions.
func (h *GraphHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateGraphRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateGraphExecutionInput{
		TraceID:         req.TraceID,
		GraphName:       req.GraphName,
		ThreadID:        req.ThreadID,
		GraphDefinition: req.GraphDefinition,
		InitialState:    req.InitialState,
	}

	exec, err := h.graphService.Create(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, graphToResponse(exec))
}

// GetByID handles GET /api/v1/graph-executions/:id.
func (h *GraphHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	exec, err := h.graphService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, graphToResponse(exec))
}

// GetByTraceID handles GET /api/v1/traces/:traceId/graph.
func (h *GraphHandler) GetByTraceID(w http.ResponseWriter, r *http.Request) {
	traceID := chi.URLParam(r, "traceId")

	exec, err := h.graphService.GetByTraceID(r.Context(), traceID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, graphToResponse(exec))
}

// List handles GET /api/v1/graph-executions.
func (h *GraphHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	input := service.GraphListInput{}

	if projectID := query.Get("project_id"); projectID != "" {
		input.ProjectID = &projectID
	}
	if traceID := query.Get("trace_id"); traceID != "" {
		input.TraceID = &traceID
	}
	if graphName := query.Get("graph_name"); graphName != "" {
		input.GraphName = &graphName
	}
	if hasErrorStr := query.Get("has_error"); hasErrorStr != "" {
		hasError := hasErrorStr == "true"
		input.HasError = &hasError
	}
	if limitStr := query.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			input.Limit = limit
		}
	}
	if offsetStr := query.Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			input.Offset = offset
		}
	}

	result, err := h.graphService.List(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	response := make([]map[string]any, 0, len(result.Items))
	for _, exec := range result.Items {
		response = append(response, graphToResponse(exec))
	}

	rest.SuccessWithMeta(w, response, result.TotalCount, result.Limit, result.Offset)
}

// SaveCheckpoint handles POST /api/v1/graph-executions/:id/checkpoints.
func (h *GraphHandler) SaveCheckpoint(w http.ResponseWriter, r *http.Request) {
	execID := chi.URLParam(r, "id")

	var req CheckpointRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateCheckpointInput{
		ThreadID:   req.ThreadID,
		StepNumber: req.StepNumber,
		State:      req.State,
		Metadata:   req.Metadata,
		ParentID:   req.ParentID,
	}

	checkpoint, err := h.graphService.SaveCheckpoint(r.Context(), execID, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, checkpointToResponse(checkpoint))
}

// AddNodeExecution handles POST /api/v1/graph-executions/:id/nodes.
func (h *GraphHandler) AddNodeExecution(w http.ResponseWriter, r *http.Request) {
	execID := chi.URLParam(r, "id")

	var req NodeExecutionRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateNodeExecutionInput{
		NodeName:    req.NodeName,
		InputState:  req.InputState,
		OutputState: req.OutputState,
		StateDeltas: req.StateDeltas,
		StartedAt:   req.StartedAt,
		EndedAt:     req.EndedAt,
		Error:       req.Error,
	}

	node, err := h.graphService.AddNodeExecution(r.Context(), execID, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, nodeExecutionToResponse(node))
}

// UpdateGraphRequest represents the request body for updating a graph execution.
type UpdateGraphRequest struct {
	FinalState map[string]any `json:"final_state,omitempty"`
	EndedAt    *time.Time     `json:"ended_at,omitempty"`
	Error      *string        `json:"error,omitempty"`
}

// Update handles PATCH /api/v1/graph-executions/:id.
func (h *GraphHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateGraphRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.UpdateGraphExecutionInput{
		FinalState: req.FinalState,
		EndedAt:    req.EndedAt,
		Error:      req.Error,
	}

	exec, err := h.graphService.Update(r.Context(), id, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, graphToResponse(exec))
}

// Delete handles DELETE /api/v1/graph-executions/:id.
func (h *GraphHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.graphService.Delete(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.NoContent(w)
}

func graphToResponse(exec *domain.GraphExecution) map[string]any {
	response := map[string]any{
		"id":         exec.ID,
		"trace_id":   exec.TraceID,
		"graph_name": exec.GraphName,
		"thread_id":  exec.ThreadID,
		"started_at": exec.StartedAt,
	}

	if exec.GraphDefinition != nil {
		response["graph_definition"] = exec.GraphDefinition
	}
	if exec.InitialState != nil {
		response["initial_state"] = exec.InitialState
	}
	if exec.FinalState != nil {
		response["final_state"] = exec.FinalState
	}
	if exec.EndedAt != nil {
		response["ended_at"] = *exec.EndedAt
	}
	if exec.Error != nil {
		response["error"] = *exec.Error
	}

	return response
}

func checkpointToResponse(cp *domain.Checkpoint) map[string]any {
	return map[string]any{
		"id":          cp.ID,
		"thread_id":   cp.ThreadID,
		"step_number": cp.StepNumber,
		"state":       cp.State,
		"metadata":    cp.Metadata,
		"created_at":  cp.CreatedAt,
	}
}

func nodeExecutionToResponse(node *domain.NodeExecution) map[string]any {
	return map[string]any{
		"id":        node.ID,
		"node_name": node.NodeName,
	}
}
