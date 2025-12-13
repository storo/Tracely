package ingestion

import (
	"time"
)

// EventType represents the type of ingestion event.
type EventType string

const (
	// EventTypeTrace represents a trace event.
	EventTypeTrace EventType = "trace"
	// EventTypeObservation represents an observation event.
	EventTypeObservation EventType = "observation"
	// EventTypeScore represents a score event.
	EventTypeScore EventType = "score"
	// EventTypeGraph represents a graph execution event.
	EventTypeGraph EventType = "graph"
)

// IngestEvent represents an event to be ingested into the system.
type IngestEvent struct {
	// Type is the type of event (trace, observation, score, graph).
	Type EventType `json:"type"`

	// Timestamp is when the event occurred.
	Timestamp time.Time `json:"timestamp"`

	// ProjectID is the project this event belongs to.
	ProjectID string `json:"project_id"`

	// Payload contains the event-specific data.
	Payload map[string]any `json:"payload"`

	// ID is the unique identifier for this event (may be empty, will be generated).
	ID string `json:"id,omitempty"`

	// TraceID is the trace this event belongs to (for observations, scores).
	TraceID string `json:"trace_id,omitempty"`

	// ParentID is the parent observation ID (for nested observations).
	ParentID string `json:"parent_id,omitempty"`
}

// ValidEventTypes returns all valid event types.
func ValidEventTypes() []EventType {
	return []EventType{
		EventTypeTrace,
		EventTypeObservation,
		EventTypeScore,
		EventTypeGraph,
	}
}

// IsValidEventType checks if the given event type is valid.
func IsValidEventType(t EventType) bool {
	switch t {
	case EventTypeTrace, EventTypeObservation, EventTypeScore, EventTypeGraph:
		return true
	default:
		return false
	}
}
