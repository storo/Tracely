package service

import (
	"time"

	"github.com/storo/tracely/internal/domain"
)

// CreateTraceInput contains the input for creating a trace.
type CreateTraceInput struct {
	Name      string         `json:"name"`
	ProjectID string         `json:"project_id"`
	SessionID *string        `json:"session_id,omitempty"`
	UserID    *string        `json:"user_id,omitempty"`
	Input     map[string]any `json:"input,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Tags      []string       `json:"tags,omitempty"`
}

// Validate validates the CreateTraceInput.
func (i CreateTraceInput) Validate() error {
	if i.Name == "" {
		return ErrNameRequired
	}
	if i.ProjectID == "" {
		return ErrProjectIDRequired
	}
	return nil
}

// UpdateTraceInput contains the input for updating a trace.
type UpdateTraceInput struct {
	Name     *string             `json:"name,omitempty"`
	Output   map[string]any      `json:"output,omitempty"`
	Metadata map[string]any      `json:"metadata,omitempty"`
	Tags     []string            `json:"tags,omitempty"`
	Status   *domain.TraceStatus `json:"status,omitempty"`
	EndedAt  *time.Time          `json:"ended_at,omitempty"`
}

// TraceListInput contains the input for listing traces.
type TraceListInput struct {
	ProjectID     *string             `json:"project_id,omitempty"`
	SessionID     *string             `json:"session_id,omitempty"`
	UserID        *string             `json:"user_id,omitempty"`
	Status        *domain.TraceStatus `json:"status,omitempty"`
	Name          *string             `json:"name,omitempty"`
	Tags          []string            `json:"tags,omitempty"`
	StartedAfter  *time.Time          `json:"started_after,omitempty"`
	StartedBefore *time.Time          `json:"started_before,omitempty"`
	Limit         int                 `json:"limit,omitempty"`
	Offset        int                 `json:"offset,omitempty"`
}

// CreateObservationInput contains the input for creating an observation.
type CreateObservationInput struct {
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

	// Generation-specific fields
	Model           *string              `json:"model,omitempty"`
	ModelParameters map[string]any       `json:"model_parameters,omitempty"`
	Usage           *domain.UsageMetrics `json:"usage,omitempty"`

	// LangGraph-specific fields
	GraphNode    *string        `json:"graph_node,omitempty"`
	GraphState   map[string]any `json:"graph_state,omitempty"`
	CheckpointID *string        `json:"checkpoint_id,omitempty"`
	ThreadID     *string        `json:"thread_id,omitempty"`
	StepNumber   *int           `json:"step_number,omitempty"`
}

// Validate validates the CreateObservationInput.
func (i CreateObservationInput) Validate() error {
	if i.TraceID == "" {
		return ErrTraceIDRequired
	}
	if i.Name == "" {
		return ErrNameRequired
	}
	if !i.Type.IsValid() {
		return ErrInvalidObservationType
	}
	return nil
}

// UpdateObservationInput contains the input for updating an observation.
type UpdateObservationInput struct {
	Name     *string                  `json:"name,omitempty"`
	Level    *domain.ObservationLevel `json:"level,omitempty"`
	Output   map[string]any           `json:"output,omitempty"`
	Metadata map[string]any           `json:"metadata,omitempty"`
	EndedAt  *time.Time               `json:"ended_at,omitempty"`

	// Generation-specific fields
	Usage *domain.UsageMetrics `json:"usage,omitempty"`

	// LangGraph-specific fields
	GraphState map[string]any `json:"graph_state,omitempty"`
}

// CreateProjectInput contains the input for creating a project.
type CreateProjectInput struct {
	Name        string         `json:"name"`
	Description *string        `json:"description,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
}

// Validate validates the CreateProjectInput.
func (i CreateProjectInput) Validate() error {
	if i.Name == "" {
		return ErrNameRequired
	}
	return nil
}

// UpdateProjectInput contains the input for updating a project.
type UpdateProjectInput struct {
	Name        *string        `json:"name,omitempty"`
	Description *string        `json:"description,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
}

// ProjectListInput contains the input for listing projects.
type ProjectListInput struct {
	Name   *string `json:"name,omitempty"`
	Limit  int     `json:"limit,omitempty"`
	Offset int     `json:"offset,omitempty"`
}

// CreateAPIKeyInput contains the input for creating an API key.
type CreateAPIKeyInput struct {
	Name    string            `json:"name"`
	KeyType domain.APIKeyType `json:"key_type"`
}

// Validate validates the CreateAPIKeyInput.
func (i CreateAPIKeyInput) Validate() error {
	if i.Name == "" {
		return ErrNameRequired
	}
	if !i.KeyType.IsValid() {
		return ErrInvalidInput
	}
	return nil
}

// CreateScoreInput contains the input for creating a score.
type CreateScoreInput struct {
	TraceID       *string               `json:"trace_id,omitempty"`
	ObservationID *string               `json:"observation_id,omitempty"`
	Name          string                `json:"name"`
	Value         any                   `json:"value"`
	ValueType     domain.ScoreValueType `json:"value_type"`
	Source        domain.ScoreSource    `json:"source"`
	Comment       *string               `json:"comment,omitempty"`
}

// Validate validates the CreateScoreInput.
func (i CreateScoreInput) Validate() error {
	if i.Name == "" {
		return ErrNameRequired
	}
	if i.Value == nil {
		return ErrScoreValueRequired
	}
	if i.TraceID == nil && i.ObservationID == nil {
		return ErrScoreTargetRequired
	}
	return nil
}

// UpdateScoreInput contains the input for updating a score.
type UpdateScoreInput struct {
	Value   any     `json:"value,omitempty"`
	Comment *string `json:"comment,omitempty"`
}

// GraphListInput contains the input for listing graph executions.
type GraphListInput struct {
	ProjectID *string `json:"project_id,omitempty"`
	TraceID   *string `json:"trace_id,omitempty"`
	GraphName *string `json:"graph_name,omitempty"`
	HasError  *bool   `json:"has_error,omitempty"`
	Limit     int     `json:"limit,omitempty"`
	Offset    int     `json:"offset,omitempty"`
}

// CreateGraphExecutionInput contains the input for creating a graph execution.
type CreateGraphExecutionInput struct {
	TraceID         string         `json:"trace_id"`
	GraphName       string         `json:"graph_name"`
	ThreadID        string         `json:"thread_id"`
	GraphDefinition map[string]any `json:"graph_definition,omitempty"`
	InitialState    map[string]any `json:"initial_state,omitempty"`
}

// Validate validates the CreateGraphExecutionInput.
func (i CreateGraphExecutionInput) Validate() error {
	if i.TraceID == "" {
		return ErrTraceIDRequired
	}
	if i.GraphName == "" {
		return ErrGraphNameRequired
	}
	return nil
}

// UpdateGraphExecutionInput contains the input for updating a graph execution.
type UpdateGraphExecutionInput struct {
	FinalState map[string]any `json:"final_state,omitempty"`
	EndedAt    *time.Time     `json:"ended_at,omitempty"`
	Error      *string        `json:"error,omitempty"`
}

// CreateCheckpointInput contains the input for creating a checkpoint.
type CreateCheckpointInput struct {
	ThreadID   string         `json:"thread_id"`
	StepNumber int            `json:"step_number"`
	State      map[string]any `json:"state"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	ParentID   *string        `json:"parent_id,omitempty"`
}

// CreateNodeExecutionInput contains the input for creating a node execution.
type CreateNodeExecutionInput struct {
	NodeName    string              `json:"node_name"`
	InputState  map[string]any      `json:"input_state,omitempty"`
	OutputState map[string]any      `json:"output_state,omitempty"`
	StateDeltas []domain.StateDelta `json:"state_deltas,omitempty"`
	StartedAt   *time.Time          `json:"started_at,omitempty"`
	EndedAt     *time.Time          `json:"ended_at,omitempty"`
	Error       *string             `json:"error,omitempty"`
}

// ListResult is a generic result type for paginated list queries.
type ListResult[T any] struct {
	Items      []T   `json:"items"`
	TotalCount int64 `json:"total_count"`
	Limit      int   `json:"limit"`
	Offset     int   `json:"offset"`
}

// ProjectStats contains aggregated statistics for a project.
type ProjectStats struct {
	TraceCount       int64   `json:"trace_count"`
	ObservationCount int64   `json:"observation_count"`
	ErrorCount       int64   `json:"error_count"`
	ErrorRate        float64 `json:"error_rate"`
	AvgDurationMs    float64 `json:"avg_duration_ms"`
	TokensUsed       int64   `json:"tokens_used"`
}

// BatchIngestInput contains the input for batch ingestion.
type BatchIngestInput struct {
	Events []BatchEventInput `json:"events"`
}

// BatchEventInput represents a single event in a batch ingestion request.
type BatchEventInput struct {
	Type      string         `json:"type"`
	ID        string         `json:"id,omitempty"`
	Timestamp *time.Time     `json:"timestamp,omitempty"`
	Body      map[string]any `json:"body"`
}

// BatchIngestResult contains the result of a batch ingestion.
type BatchIngestResult struct {
	Processed int      `json:"processed"`
	Errors    []string `json:"errors,omitempty"`
}
