package service

import "errors"

// Service-level errors.
var (
	// ErrInvalidInput is returned when input validation fails.
	ErrInvalidInput = errors.New("invalid input")

	// ErrTraceNotFound is returned when a trace is not found.
	ErrTraceNotFound = errors.New("trace not found")

	// ErrObservationNotFound is returned when an observation is not found.
	ErrObservationNotFound = errors.New("observation not found")

	// ErrProjectNotFound is returned when a project is not found.
	ErrProjectNotFound = errors.New("project not found")

	// ErrScoreNotFound is returned when a score is not found.
	ErrScoreNotFound = errors.New("score not found")

	// ErrGraphExecutionNotFound is returned when a graph execution is not found.
	ErrGraphExecutionNotFound = errors.New("graph execution not found")

	// ErrAPIKeyNotFound is returned when an API key is not found.
	ErrAPIKeyNotFound = errors.New("api key not found")

	// ErrUnauthorized is returned when authentication fails.
	ErrUnauthorized = errors.New("unauthorized")

	// ErrDuplicateKey is returned when trying to create a duplicate resource.
	ErrDuplicateKey = errors.New("duplicate key")

	// ErrNameRequired is returned when name is missing.
	ErrNameRequired = errors.New("name is required")

	// ErrProjectIDRequired is returned when project ID is missing.
	ErrProjectIDRequired = errors.New("project ID is required")

	// ErrTraceIDRequired is returned when trace ID is missing.
	ErrTraceIDRequired = errors.New("trace ID is required")

	// ErrObservationTypeRequired is returned when observation type is missing.
	ErrObservationTypeRequired = errors.New("observation type is required")

	// ErrInvalidObservationType is returned when observation type is invalid.
	ErrInvalidObservationType = errors.New("invalid observation type")

	// ErrScoreValueRequired is returned when score value is missing.
	ErrScoreValueRequired = errors.New("score value is required")

	// ErrScoreTargetRequired is returned when neither trace ID nor observation ID is provided for a score.
	ErrScoreTargetRequired = errors.New("either trace ID or observation ID is required for score")

	// ErrGraphNameRequired is returned when graph name is missing.
	ErrGraphNameRequired = errors.New("graph name is required")
)
