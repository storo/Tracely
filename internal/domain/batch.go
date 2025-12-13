package domain

import "time"

// EventType identifies the type of event in a batch ingestion.
type EventType string

const (
	// EventTypeTrace represents a trace event.
	EventTypeTrace EventType = "trace"
	// EventTypeObservation represents an observation event.
	EventTypeObservation EventType = "observation"
	// EventTypeScore represents a score event.
	EventTypeScore EventType = "score"
)

// validEventTypes contains all valid event types.
var validEventTypes = map[EventType]bool{
	EventTypeTrace:       true,
	EventTypeObservation: true,
	EventTypeScore:       true,
}

// IsValid returns true if the event type is valid.
func (t EventType) IsValid() bool {
	return validEventTypes[t]
}

// String returns the string representation of the event type.
func (t EventType) String() string {
	return string(t)
}

// BatchEvent represents a single event in a batch ingestion request.
type BatchEvent struct {
	// Type identifies what kind of event this is (trace, observation, score).
	Type EventType `json:"type"`

	// ID is an optional client-provided identifier for the event.
	ID string `json:"id,omitempty"`

	// Timestamp is an optional client-provided timestamp for the event.
	Timestamp *time.Time `json:"timestamp,omitempty"`

	// Body contains the event-specific data.
	Body map[string]any `json:"body"`
}

// Validate checks if the batch event has all required fields.
func (e *BatchEvent) Validate() error {
	if !e.Type.IsValid() {
		return ErrInvalidEventType
	}
	if e.Body == nil {
		return ErrEventBodyRequired
	}
	return nil
}
