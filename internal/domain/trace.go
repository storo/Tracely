package domain

import (
	"time"

	"github.com/google/uuid"
)

// TraceStatus represents the status of a trace.
type TraceStatus string

const (
	// TraceStatusRunning indicates the trace is currently running.
	TraceStatusRunning TraceStatus = "RUNNING"
	// TraceStatusCompleted indicates the trace completed successfully.
	TraceStatusCompleted TraceStatus = "COMPLETED"
	// TraceStatusError indicates the trace ended with an error.
	TraceStatusError TraceStatus = "ERROR"
)

// validTraceStatuses contains all valid trace statuses.
var validTraceStatuses = map[TraceStatus]bool{
	TraceStatusRunning:   true,
	TraceStatusCompleted: true,
	TraceStatusError:     true,
}

// IsValid returns true if the status is a valid TraceStatus.
func (s TraceStatus) IsValid() bool {
	return validTraceStatuses[s]
}

// String returns the string representation of the status.
func (s TraceStatus) String() string {
	return string(s)
}

// Trace represents a single execution trace in the observability system.
// It is the root entity that contains observations, generations, and events.
type Trace struct {
	// ID is the unique identifier for the trace.
	ID string `json:"id"`

	// ProjectID is the ID of the project this trace belongs to.
	ProjectID string `json:"project_id"`

	// SessionID is an optional identifier for grouping related traces.
	SessionID *string `json:"session_id,omitempty"`

	// UserID is an optional identifier for the user who initiated the trace.
	UserID *string `json:"user_id,omitempty"`

	// Name is the human-readable name of the trace.
	Name string `json:"name"`

	// Input is the input data for the trace.
	Input map[string]any `json:"input,omitempty"`

	// Output is the output data from the trace.
	Output map[string]any `json:"output,omitempty"`

	// Metadata contains additional key-value pairs for the trace.
	Metadata map[string]any `json:"metadata,omitempty"`

	// Tags are labels for categorizing and filtering traces.
	Tags []string `json:"tags,omitempty"`

	// Status indicates the current state of the trace.
	Status TraceStatus `json:"status"`

	// StartedAt is when the trace started.
	StartedAt time.Time `json:"started_at"`

	// EndedAt is when the trace ended (nil if still running).
	EndedAt *time.Time `json:"ended_at,omitempty"`
}

// Validate checks if the trace has all required fields.
func (t *Trace) Validate() error {
	if t.ID == "" {
		return ErrTraceIDRequired
	}
	if t.Name == "" {
		return ErrTraceNameRequired
	}
	return nil
}

// IsRunning returns true if the trace is currently running.
func (t *Trace) IsRunning() bool {
	return t.Status == TraceStatusRunning
}

// IsCompleted returns true if the trace completed successfully.
func (t *Trace) IsCompleted() bool {
	return t.Status == TraceStatusCompleted
}

// HasError returns true if the trace ended with an error.
func (t *Trace) HasError() bool {
	return t.Status == TraceStatusError
}

// Complete marks the trace as completed with the given output.
func (t *Trace) Complete(output map[string]any) {
	t.Status = TraceStatusCompleted
	t.Output = output
	now := time.Now().UTC()
	t.EndedAt = &now
}

// Fail marks the trace as failed with the given error message.
func (t *Trace) Fail(errorMsg string) {
	t.Status = TraceStatusError
	now := time.Now().UTC()
	t.EndedAt = &now
	if t.Metadata == nil {
		t.Metadata = make(map[string]any)
	}
	t.Metadata["error"] = errorMsg
}

// Duration returns the duration of the trace.
// Returns 0 if the trace hasn't ended yet.
func (t *Trace) Duration() time.Duration {
	if t.EndedAt == nil {
		return 0
	}
	return t.EndedAt.Sub(t.StartedAt)
}

// TraceOption is a functional option for creating a new Trace.
type TraceOption func(*Trace)

// WithInput sets the input for the trace.
func WithInput(input map[string]any) TraceOption {
	return func(t *Trace) {
		t.Input = input
	}
}

// WithMetadata sets the metadata for the trace.
func WithMetadata(metadata map[string]any) TraceOption {
	return func(t *Trace) {
		t.Metadata = metadata
	}
}

// WithSessionID sets the session ID for the trace.
func WithSessionID(sessionID *string) TraceOption {
	return func(t *Trace) {
		t.SessionID = sessionID
	}
}

// WithUserID sets the user ID for the trace.
func WithUserID(userID *string) TraceOption {
	return func(t *Trace) {
		t.UserID = userID
	}
}

// WithTags sets the tags for the trace.
func WithTags(tags []string) TraceOption {
	return func(t *Trace) {
		t.Tags = tags
	}
}

// NewTrace creates a new Trace with the given name and project ID.
func NewTrace(name, projectID string, opts ...TraceOption) *Trace {
	t := &Trace{
		ID:        uuid.New().String(),
		Name:      name,
		ProjectID: projectID,
		Status:    TraceStatusRunning,
		StartedAt: time.Now().UTC(),
	}

	for _, opt := range opts {
		opt(t)
	}

	return t
}
