package domain

import (
	"time"

	"github.com/google/uuid"
)

// ObservationType represents the type of observation.
type ObservationType string

const (
	// ObservationTypeSpan represents a span observation (a unit of work).
	ObservationTypeSpan ObservationType = "SPAN"
	// ObservationTypeGeneration represents an LLM generation.
	ObservationTypeGeneration ObservationType = "GENERATION"
	// ObservationTypeEvent represents a discrete event.
	ObservationTypeEvent ObservationType = "EVENT"
)

// validObservationTypes contains all valid observation types.
var validObservationTypes = map[ObservationType]bool{
	ObservationTypeSpan:       true,
	ObservationTypeGeneration: true,
	ObservationTypeEvent:      true,
}

// IsValid returns true if the type is a valid ObservationType.
func (t ObservationType) IsValid() bool {
	return validObservationTypes[t]
}

// String returns the string representation of the type.
func (t ObservationType) String() string {
	return string(t)
}

// ObservationLevel represents the severity level of an observation.
type ObservationLevel string

const (
	// ObservationLevelDebug is for detailed debugging information.
	ObservationLevelDebug ObservationLevel = "DEBUG"
	// ObservationLevelInfo is for general informational messages.
	ObservationLevelInfo ObservationLevel = "INFO"
	// ObservationLevelWarning is for warning messages.
	ObservationLevelWarning ObservationLevel = "WARNING"
	// ObservationLevelError is for error messages.
	ObservationLevelError ObservationLevel = "ERROR"
)

// validObservationLevels contains all valid observation levels.
var validObservationLevels = map[ObservationLevel]bool{
	ObservationLevelDebug:   true,
	ObservationLevelInfo:    true,
	ObservationLevelWarning: true,
	ObservationLevelError:   true,
}

// IsValid returns true if the level is a valid ObservationLevel.
func (l ObservationLevel) IsValid() bool {
	return validObservationLevels[l]
}

// String returns the string representation of the level.
func (l ObservationLevel) String() string {
	return string(l)
}

// UsageMetrics contains token usage information for LLM calls.
type UsageMetrics struct {
	// InputTokens is the number of tokens in the input/prompt.
	InputTokens int `json:"input_tokens,omitempty"`
	// OutputTokens is the number of tokens in the output/completion.
	OutputTokens int `json:"output_tokens,omitempty"`
	// TotalCost is the estimated cost in USD.
	TotalCost *float64 `json:"total_cost,omitempty"`
}

// TotalTokens returns the total number of tokens used.
func (u UsageMetrics) TotalTokens() int {
	return u.InputTokens + u.OutputTokens
}

// Observation represents a single observation within a trace.
// It can be a span (unit of work), generation (LLM call), or event (discrete occurrence).
type Observation struct {
	// ID is the unique identifier for the observation.
	ID string `json:"id"`

	// TraceID is the ID of the trace this observation belongs to.
	TraceID string `json:"trace_id"`

	// ParentID is the ID of the parent observation (for nested observations).
	ParentID *string `json:"parent_id,omitempty"`

	// Type indicates whether this is a SPAN, GENERATION, or EVENT.
	Type ObservationType `json:"type"`

	// Name is the human-readable name of the observation.
	Name string `json:"name"`

	// Level is the severity level of the observation.
	Level ObservationLevel `json:"level,omitempty"`

	// Input is the input data for the observation.
	Input map[string]any `json:"input,omitempty"`

	// Output is the output data from the observation.
	Output map[string]any `json:"output,omitempty"`

	// Metadata contains additional key-value pairs.
	Metadata map[string]any `json:"metadata,omitempty"`

	// StartedAt is when the observation started.
	StartedAt time.Time `json:"started_at"`

	// EndedAt is when the observation ended (nil if still running).
	EndedAt *time.Time `json:"ended_at,omitempty"`

	// Generation-specific fields

	// Model is the name of the LLM model used (for generations).
	Model *string `json:"model,omitempty"`

	// ModelParameters contains model configuration (temperature, max_tokens, etc.).
	ModelParameters map[string]any `json:"model_parameters,omitempty"`

	// Usage contains token usage metrics (for generations).
	Usage *UsageMetrics `json:"usage,omitempty"`

	// CompletionStartTime is when the first token was received (for streaming).
	CompletionStartTime *time.Time `json:"completion_start_time,omitempty"`

	// LangGraph-specific fields

	// GraphNode is the name of the graph node this observation represents.
	GraphNode *string `json:"graph_node,omitempty"`

	// GraphState is the state at this point in the graph execution.
	GraphState map[string]any `json:"graph_state,omitempty"`

	// CheckpointID is the ID of the checkpoint associated with this observation.
	CheckpointID *string `json:"checkpoint_id,omitempty"`

	// ThreadID is the thread ID for LangGraph executions.
	ThreadID *string `json:"thread_id,omitempty"`

	// StepNumber is the step number in the graph execution.
	StepNumber *int `json:"step_number,omitempty"`
}

// Validate checks if the observation has all required fields.
func (o *Observation) Validate() error {
	if o.ID == "" {
		return ErrObservationIDRequired
	}
	if o.TraceID == "" {
		return ErrObservationTraceIDRequired
	}
	if !o.Type.IsValid() {
		return ErrObservationTypeInvalid
	}
	return nil
}

// IsSpan returns true if this is a span observation.
func (o *Observation) IsSpan() bool {
	return o.Type == ObservationTypeSpan
}

// IsGeneration returns true if this is a generation observation.
func (o *Observation) IsGeneration() bool {
	return o.Type == ObservationTypeGeneration
}

// IsEvent returns true if this is an event observation.
func (o *Observation) IsEvent() bool {
	return o.Type == ObservationTypeEvent
}

// Complete marks the observation as completed with the given output.
func (o *Observation) Complete(output map[string]any) {
	o.Output = output
	now := time.Now().UTC()
	o.EndedAt = &now
}

// Duration returns the duration of the observation.
// Returns 0 if the observation hasn't ended yet.
func (o *Observation) Duration() time.Duration {
	if o.EndedAt == nil {
		return 0
	}
	return o.EndedAt.Sub(o.StartedAt)
}

// NewSpan creates a new span observation.
func NewSpan(traceID, name string, parentID *string) *Observation {
	return &Observation{
		ID:        uuid.New().String(),
		TraceID:   traceID,
		ParentID:  parentID,
		Type:      ObservationTypeSpan,
		Name:      name,
		Level:     ObservationLevelInfo,
		StartedAt: time.Now().UTC(),
	}
}

// NewGeneration creates a new generation observation for LLM calls.
func NewGeneration(traceID, name, model string, parentID *string) *Observation {
	return &Observation{
		ID:        uuid.New().String(),
		TraceID:   traceID,
		ParentID:  parentID,
		Type:      ObservationTypeGeneration,
		Name:      name,
		Model:     &model,
		Level:     ObservationLevelInfo,
		StartedAt: time.Now().UTC(),
	}
}

// NewEvent creates a new event observation.
func NewEvent(traceID, name string, level ObservationLevel) *Observation {
	return &Observation{
		ID:        uuid.New().String(),
		TraceID:   traceID,
		Type:      ObservationTypeEvent,
		Name:      name,
		Level:     level,
		StartedAt: time.Now().UTC(),
	}
}
