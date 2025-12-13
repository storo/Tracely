package ingestion

import "errors"

// Validation errors.
var (
	// ErrInvalidEventType indicates an unknown or empty event type.
	ErrInvalidEventType = errors.New("invalid event type")

	// ErrMissingProjectID indicates the project ID is required but missing.
	ErrMissingProjectID = errors.New("project ID is required")

	// ErrMissingPayload indicates the payload is required but missing.
	ErrMissingPayload = errors.New("payload is required")

	// ErrMissingTraceID indicates a trace ID is required but missing.
	ErrMissingTraceID = errors.New("trace ID is required")

	// ErrMissingName indicates the name field is required but missing.
	ErrMissingName = errors.New("name is required")

	// ErrInvalidTimestamp indicates the timestamp is invalid.
	ErrInvalidTimestamp = errors.New("invalid timestamp")
)

// Pipeline errors.
var (
	// ErrPipelineClosed indicates the pipeline has been closed and cannot accept events.
	ErrPipelineClosed = errors.New("pipeline is closed")

	// ErrBatchFull indicates the batch is full and cannot accept more events.
	ErrBatchFull = errors.New("batch is full")

	// ErrQueueFull indicates the queue is full and cannot accept more events.
	ErrQueueFull = errors.New("queue is full")
)

// ValidationError wraps a validation error with additional context.
type ValidationError struct {
	Field   string
	Message string
	Err     error
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	if e.Field != "" {
		return e.Field + ": " + e.Message
	}
	return e.Message
}

// Unwrap returns the underlying error.
func (e *ValidationError) Unwrap() error {
	return e.Err
}

// NewValidationError creates a new validation error.
func NewValidationError(field, message string, err error) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
		Err:     err,
	}
}
