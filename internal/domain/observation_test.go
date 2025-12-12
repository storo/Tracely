package domain_test

import (
	"testing"
	"time"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObservationType_IsValid(t *testing.T) {
	tests := []struct {
		name    string
		obsType domain.ObservationType
		valid   bool
	}{
		{"span", domain.ObservationTypeSpan, true},
		{"generation", domain.ObservationTypeGeneration, true},
		{"event", domain.ObservationTypeEvent, true},
		{"invalid", domain.ObservationType("INVALID"), false},
		{"empty", domain.ObservationType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.obsType.IsValid())
		})
	}
}

func TestObservationLevel_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		level domain.ObservationLevel
		valid bool
	}{
		{"debug", domain.ObservationLevelDebug, true},
		{"info", domain.ObservationLevelInfo, true},
		{"warning", domain.ObservationLevelWarning, true},
		{"error", domain.ObservationLevelError, true},
		{"invalid", domain.ObservationLevel("INVALID"), false},
		{"empty", domain.ObservationLevel(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.level.IsValid())
		})
	}
}

func TestObservation_Validate(t *testing.T) {
	validObs := domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		Type:      domain.ObservationTypeSpan,
		Name:      "test-observation",
		StartedAt: testutil.NowUTC(),
	}

	tests := []struct {
		name    string
		modify  func(*domain.Observation)
		wantErr error
	}{
		{
			name:    "valid observation",
			modify:  func(o *domain.Observation) {},
			wantErr: nil,
		},
		{
			name:    "missing ID",
			modify:  func(o *domain.Observation) { o.ID = "" },
			wantErr: domain.ErrObservationIDRequired,
		},
		{
			name:    "missing trace ID",
			modify:  func(o *domain.Observation) { o.TraceID = "" },
			wantErr: domain.ErrObservationTraceIDRequired,
		},
		{
			name:    "invalid type",
			modify:  func(o *domain.Observation) { o.Type = "INVALID" },
			wantErr: domain.ErrObservationTypeInvalid,
		},
		{
			name: "with parent ID",
			modify: func(o *domain.Observation) {
				o.ParentID = testutil.StringPtr(testutil.NewUUID())
			},
			wantErr: nil,
		},
		{
			name: "generation type with model",
			modify: func(o *domain.Observation) {
				o.Type = domain.ObservationTypeGeneration
				o.Model = testutil.StringPtr("gpt-4")
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obs := validObs // copy
			tt.modify(&obs)

			err := obs.Validate()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestObservation_IsSpan(t *testing.T) {
	tests := []struct {
		obsType  domain.ObservationType
		expected bool
	}{
		{domain.ObservationTypeSpan, true},
		{domain.ObservationTypeGeneration, false},
		{domain.ObservationTypeEvent, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.obsType), func(t *testing.T) {
			obs := domain.Observation{Type: tt.obsType}
			assert.Equal(t, tt.expected, obs.IsSpan())
		})
	}
}

func TestObservation_IsGeneration(t *testing.T) {
	tests := []struct {
		obsType  domain.ObservationType
		expected bool
	}{
		{domain.ObservationTypeSpan, false},
		{domain.ObservationTypeGeneration, true},
		{domain.ObservationTypeEvent, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.obsType), func(t *testing.T) {
			obs := domain.Observation{Type: tt.obsType}
			assert.Equal(t, tt.expected, obs.IsGeneration())
		})
	}
}

func TestObservation_IsEvent(t *testing.T) {
	tests := []struct {
		obsType  domain.ObservationType
		expected bool
	}{
		{domain.ObservationTypeSpan, false},
		{domain.ObservationTypeGeneration, false},
		{domain.ObservationTypeEvent, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.obsType), func(t *testing.T) {
			obs := domain.Observation{Type: tt.obsType}
			assert.Equal(t, tt.expected, obs.IsEvent())
		})
	}
}

func TestObservation_Complete(t *testing.T) {
	obs := domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		Type:      domain.ObservationTypeSpan,
		Name:      "test-span",
		StartedAt: testutil.NowUTC(),
	}

	output := map[string]any{"result": "done"}
	obs.Complete(output)

	assert.Equal(t, output, obs.Output)
	require.NotNil(t, obs.EndedAt)
	assert.True(t, obs.EndedAt.After(obs.StartedAt) || obs.EndedAt.Equal(obs.StartedAt))
}

func TestObservation_Duration(t *testing.T) {
	start := testutil.NowUTC()
	end := start.Add(3 * time.Second)

	tests := []struct {
		name     string
		obs      domain.Observation
		expected time.Duration
	}{
		{
			name: "completed observation",
			obs: domain.Observation{
				StartedAt: start,
				EndedAt:   &end,
			},
			expected: 3 * time.Second,
		},
		{
			name: "running observation",
			obs: domain.Observation{
				StartedAt: start,
				EndedAt:   nil,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.obs.Duration())
		})
	}
}

func TestNewSpan(t *testing.T) {
	traceID := testutil.NewUUID()
	name := "my-span"
	parentID := testutil.StringPtr(testutil.NewUUID())

	span := domain.NewSpan(traceID, name, parentID)

	assert.NotEmpty(t, span.ID)
	assert.Equal(t, traceID, span.TraceID)
	assert.Equal(t, name, span.Name)
	assert.Equal(t, parentID, span.ParentID)
	assert.Equal(t, domain.ObservationTypeSpan, span.Type)
	assert.Equal(t, domain.ObservationLevelInfo, span.Level)
	assert.False(t, span.StartedAt.IsZero())
}

func TestNewGeneration(t *testing.T) {
	traceID := testutil.NewUUID()
	name := "llm-call"
	model := "claude-3-opus"
	parentID := testutil.StringPtr(testutil.NewUUID())

	gen := domain.NewGeneration(traceID, name, model, parentID)

	assert.NotEmpty(t, gen.ID)
	assert.Equal(t, traceID, gen.TraceID)
	assert.Equal(t, name, gen.Name)
	assert.Equal(t, parentID, gen.ParentID)
	assert.Equal(t, domain.ObservationTypeGeneration, gen.Type)
	assert.NotNil(t, gen.Model)
	assert.Equal(t, model, *gen.Model)
	assert.False(t, gen.StartedAt.IsZero())
}

func TestNewEvent(t *testing.T) {
	traceID := testutil.NewUUID()
	name := "user-feedback"
	level := domain.ObservationLevelWarning

	event := domain.NewEvent(traceID, name, level)

	assert.NotEmpty(t, event.ID)
	assert.Equal(t, traceID, event.TraceID)
	assert.Equal(t, name, event.Name)
	assert.Equal(t, domain.ObservationTypeEvent, event.Type)
	assert.Equal(t, level, event.Level)
	assert.False(t, event.StartedAt.IsZero())
}

func TestUsageMetrics_TotalTokens(t *testing.T) {
	tests := []struct {
		name     string
		usage    domain.UsageMetrics
		expected int
	}{
		{
			name:     "with input and output tokens",
			usage:    domain.UsageMetrics{InputTokens: 100, OutputTokens: 50},
			expected: 150,
		},
		{
			name:     "zero tokens",
			usage:    domain.UsageMetrics{},
			expected: 0,
		},
		{
			name:     "only input tokens",
			usage:    domain.UsageMetrics{InputTokens: 100},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.usage.TotalTokens())
		})
	}
}
