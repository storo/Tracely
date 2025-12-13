package ingestion

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidator_Validate_ValidTraceEvent(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload: map[string]any{
			"name": "my-trace",
		},
	}

	err := validator.Validate(event)

	assert.NoError(t, err)
}

func TestValidator_Validate_ValidObservationEvent(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeObservation,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "trace-123",
		Payload: map[string]any{
			"name": "my-observation",
			"type": "SPAN",
		},
	}

	err := validator.Validate(event)

	assert.NoError(t, err)
}

func TestValidator_Validate_ValidScoreEvent(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeScore,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "trace-123",
		Payload: map[string]any{
			"name":  "accuracy",
			"value": 0.95,
		},
	}

	err := validator.Validate(event)

	assert.NoError(t, err)
}

func TestValidator_Validate_ValidGraphEvent(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeGraph,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "trace-123",
		Payload: map[string]any{
			"graph_name": "my-graph",
			"thread_id":  "thread-1",
		},
	}

	err := validator.Validate(event)

	assert.NoError(t, err)
}

func TestValidator_Validate_InvalidEventType(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventType("invalid"),
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidEventType)
}

func TestValidator_Validate_EmptyEventType(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventType(""),
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidEventType)
}

func TestValidator_Validate_MissingProjectID(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "",
		Payload:   map[string]any{"name": "test"},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingProjectID)
}

func TestValidator_Validate_MissingPayload(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload:   nil,
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingPayload)
}

func TestValidator_Validate_EmptyPayload(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload:   map[string]any{},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingPayload)
}

func TestValidator_Validate_TraceWithoutName(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		Payload: map[string]any{
			"input": "some input",
		},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingName)
}

func TestValidator_Validate_ObservationWithoutTraceID(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeObservation,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "",
		Payload: map[string]any{
			"name": "my-observation",
			"type": "SPAN",
		},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingTraceID)
}

func TestValidator_Validate_ObservationWithoutName(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeObservation,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "trace-123",
		Payload: map[string]any{
			"type": "SPAN",
		},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingName)
}

func TestValidator_Validate_ScoreWithoutTraceID(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeScore,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "",
		Payload: map[string]any{
			"name":  "accuracy",
			"value": 0.95,
		},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingTraceID)
}

func TestValidator_Validate_ScoreWithoutName(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeScore,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "trace-123",
		Payload: map[string]any{
			"value": 0.95,
		},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingName)
}

func TestValidator_Validate_GraphWithoutTraceID(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeGraph,
		Timestamp: time.Now(),
		ProjectID: "proj-123",
		TraceID:   "",
		Payload: map[string]any{
			"graph_name": "my-graph",
		},
	}

	err := validator.Validate(event)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMissingTraceID)
}

func TestValidator_Validate_ZeroTimestamp(t *testing.T) {
	validator := NewValidator()
	event := &IngestEvent{
		Type:      EventTypeTrace,
		Timestamp: time.Time{},
		ProjectID: "proj-123",
		Payload:   map[string]any{"name": "test"},
	}

	// Zero timestamp should be allowed (will be enriched later)
	err := validator.Validate(event)

	assert.NoError(t, err)
}

func TestValidator_ValidateBatch_AllValid(t *testing.T) {
	validator := NewValidator()
	events := []*IngestEvent{
		{
			Type:      EventTypeTrace,
			Timestamp: time.Now(),
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "trace-1"},
		},
		{
			Type:      EventTypeTrace,
			Timestamp: time.Now(),
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "trace-2"},
		},
	}

	results := validator.ValidateBatch(events)

	require.Len(t, results, 2)
	assert.NoError(t, results[0])
	assert.NoError(t, results[1])
}

func TestValidator_ValidateBatch_MixedResults(t *testing.T) {
	validator := NewValidator()
	events := []*IngestEvent{
		{
			Type:      EventTypeTrace,
			Timestamp: time.Now(),
			ProjectID: "proj-123",
			Payload:   map[string]any{"name": "valid-trace"},
		},
		{
			Type:      EventTypeTrace,
			Timestamp: time.Now(),
			ProjectID: "", // Invalid - missing project ID
			Payload:   map[string]any{"name": "invalid-trace"},
		},
		{
			Type:      EventTypeObservation,
			Timestamp: time.Now(),
			ProjectID: "proj-123",
			TraceID:   "trace-123",
			Payload:   map[string]any{"name": "valid-obs"},
		},
	}

	results := validator.ValidateBatch(events)

	require.Len(t, results, 3)
	assert.NoError(t, results[0])
	assert.ErrorIs(t, results[1], ErrMissingProjectID)
	assert.NoError(t, results[2])
}

func TestValidator_ValidateBatch_EmptyBatch(t *testing.T) {
	validator := NewValidator()
	events := []*IngestEvent{}

	results := validator.ValidateBatch(events)

	assert.Empty(t, results)
}

func TestValidator_ValidateBatch_NilEvents(t *testing.T) {
	validator := NewValidator()

	results := validator.ValidateBatch(nil)

	assert.Empty(t, results)
}
