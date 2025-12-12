package domain

import (
	"time"

	"github.com/google/uuid"
)

// ScoreSource represents the source of a score.
type ScoreSource string

const (
	// ScoreSourceAPI indicates the score was created via API.
	ScoreSourceAPI ScoreSource = "API"
	// ScoreSourceAnnotation indicates the score was created by human annotation.
	ScoreSourceAnnotation ScoreSource = "ANNOTATION"
	// ScoreSourceEval indicates the score was created by an evaluation.
	ScoreSourceEval ScoreSource = "EVAL"
)

// validScoreSources contains all valid score sources.
var validScoreSources = map[ScoreSource]bool{
	ScoreSourceAPI:        true,
	ScoreSourceAnnotation: true,
	ScoreSourceEval:       true,
}

// IsValid returns true if the source is a valid ScoreSource.
func (s ScoreSource) IsValid() bool {
	return validScoreSources[s]
}

// String returns the string representation of the source.
func (s ScoreSource) String() string {
	return string(s)
}

// ScoreValueType represents the type of the score value.
type ScoreValueType string

const (
	// ScoreValueTypeNumeric indicates a numeric score (float64).
	ScoreValueTypeNumeric ScoreValueType = "NUMERIC"
	// ScoreValueTypeBoolean indicates a boolean score.
	ScoreValueTypeBoolean ScoreValueType = "BOOLEAN"
	// ScoreValueTypeCategorical indicates a categorical/string score.
	ScoreValueTypeCategorical ScoreValueType = "CATEGORICAL"
)

// validScoreValueTypes contains all valid score value types.
var validScoreValueTypes = map[ScoreValueType]bool{
	ScoreValueTypeNumeric:     true,
	ScoreValueTypeBoolean:     true,
	ScoreValueTypeCategorical: true,
}

// IsValid returns true if the value type is valid.
func (t ScoreValueType) IsValid() bool {
	return validScoreValueTypes[t]
}

// String returns the string representation of the value type.
func (t ScoreValueType) String() string {
	return string(t)
}

// Score represents an evaluation or feedback score for a trace or observation.
type Score struct {
	// ID is the unique identifier for the score.
	ID string `json:"id"`

	// TraceID is the ID of the trace this score is for (optional).
	TraceID *string `json:"trace_id,omitempty"`

	// ObservationID is the ID of the observation this score is for (optional).
	ObservationID *string `json:"observation_id,omitempty"`

	// Name is the name of the score metric.
	Name string `json:"name"`

	// Value is the score value (can be float64, bool, or string).
	Value any `json:"value"`

	// ValueType indicates what type of value this score contains.
	ValueType ScoreValueType `json:"value_type"`

	// Source indicates where the score came from.
	Source ScoreSource `json:"source"`

	// Comment is an optional comment about the score.
	Comment *string `json:"comment,omitempty"`

	// CreatedAt is when the score was created.
	CreatedAt time.Time `json:"created_at"`
}

// Validate checks if the score has all required fields.
func (s *Score) Validate() error {
	if s.Name == "" {
		return ErrScoreNameRequired
	}
	return nil
}

// NumericValue returns the score value as a float64 if it is numeric.
func (s *Score) NumericValue() (float64, bool) {
	switch v := s.Value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	default:
		return 0, false
	}
}

// BooleanValue returns the score value as a bool if it is boolean.
func (s *Score) BooleanValue() (bool, bool) {
	v, ok := s.Value.(bool)
	return v, ok
}

// CategoricalValue returns the score value as a string if it is categorical.
func (s *Score) CategoricalValue() (string, bool) {
	v, ok := s.Value.(string)
	return v, ok
}

// NewScore creates a new Score with the given parameters.
func NewScore(name string, value any, traceID, observationID *string) *Score {
	valueType := ScoreValueTypeNumeric
	switch value.(type) {
	case bool:
		valueType = ScoreValueTypeBoolean
	case string:
		valueType = ScoreValueTypeCategorical
	}

	return &Score{
		ID:            uuid.New().String(),
		Name:          name,
		Value:         value,
		ValueType:     valueType,
		TraceID:       traceID,
		ObservationID: observationID,
		Source:        ScoreSourceAPI,
		CreatedAt:     time.Now().UTC(),
	}
}
