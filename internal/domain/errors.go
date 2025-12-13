// Package domain contains the core domain models and business logic.
package domain

import "errors"

// Trace errors
var (
	// ErrTraceNotFound is returned when a trace cannot be found.
	ErrTraceNotFound = errors.New("trace not found")
	// ErrTraceIDRequired is returned when trace ID is missing.
	ErrTraceIDRequired = errors.New("trace ID is required")
	// ErrTraceNameRequired is returned when trace name is missing.
	ErrTraceNameRequired = errors.New("trace name is required")
)

// Observation errors
var (
	// ErrObservationNotFound is returned when an observation cannot be found.
	ErrObservationNotFound = errors.New("observation not found")
	// ErrObservationIDRequired is returned when observation ID is missing.
	ErrObservationIDRequired = errors.New("observation ID is required")
	// ErrObservationTraceIDRequired is returned when observation trace ID is missing.
	ErrObservationTraceIDRequired = errors.New("observation trace ID is required")
	// ErrObservationTypeInvalid is returned when observation type is invalid.
	ErrObservationTypeInvalid = errors.New("observation type is invalid")
)

// Project errors
var (
	// ErrProjectNotFound is returned when a project cannot be found.
	ErrProjectNotFound = errors.New("project not found")
	// ErrProjectIDRequired is returned when project ID is missing.
	ErrProjectIDRequired = errors.New("project ID is required")
	// ErrProjectNameRequired is returned when project name is missing.
	ErrProjectNameRequired = errors.New("project name is required")
)

// Score errors
var (
	// ErrScoreNotFound is returned when a score cannot be found.
	ErrScoreNotFound = errors.New("score not found")
	// ErrScoreNameRequired is returned when score name is missing.
	ErrScoreNameRequired = errors.New("score name is required")
	// ErrScoreValueInvalid is returned when score value is invalid.
	ErrScoreValueInvalid = errors.New("score value is invalid")
)

// Graph errors
var (
	// ErrGraphExecutionNotFound is returned when a graph execution cannot be found.
	ErrGraphExecutionNotFound = errors.New("graph execution not found")
)

// Batch errors
var (
	// ErrInvalidEventType is returned when an event type is invalid.
	ErrInvalidEventType = errors.New("invalid event type")
	// ErrEventBodyRequired is returned when event body is missing.
	ErrEventBodyRequired = errors.New("event body is required")
)

// General errors
var (
	// ErrInvalidInput is returned when input validation fails.
	ErrInvalidInput = errors.New("invalid input")
)

// notFoundErrors contains all "not found" type errors.
var notFoundErrors = []error{
	ErrTraceNotFound,
	ErrObservationNotFound,
	ErrProjectNotFound,
	ErrScoreNotFound,
	ErrGraphExecutionNotFound,
}

// validationErrors contains all validation type errors.
var validationErrors = []error{
	ErrTraceIDRequired,
	ErrTraceNameRequired,
	ErrObservationIDRequired,
	ErrObservationTraceIDRequired,
	ErrObservationTypeInvalid,
	ErrProjectIDRequired,
	ErrProjectNameRequired,
	ErrScoreNameRequired,
	ErrScoreValueInvalid,
	ErrInvalidEventType,
	ErrEventBodyRequired,
	ErrInvalidInput,
}

// IsNotFoundError returns true if the error is a "not found" type error.
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	for _, e := range notFoundErrors {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// IsValidationError returns true if the error is a validation type error.
func IsValidationError(err error) bool {
	if err == nil {
		return false
	}
	for _, e := range validationErrors {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}
