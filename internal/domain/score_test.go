package domain_test

import (
	"testing"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
)

func TestScoreSource_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		source domain.ScoreSource
		valid  bool
	}{
		{"api", domain.ScoreSourceAPI, true},
		{"annotation", domain.ScoreSourceAnnotation, true},
		{"eval", domain.ScoreSourceEval, true},
		{"invalid", domain.ScoreSource("INVALID"), false},
		{"empty", domain.ScoreSource(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.source.IsValid())
		})
	}
}

func TestScoreValueType_IsValid(t *testing.T) {
	tests := []struct {
		name      string
		valueType domain.ScoreValueType
		valid     bool
	}{
		{"numeric", domain.ScoreValueTypeNumeric, true},
		{"boolean", domain.ScoreValueTypeBoolean, true},
		{"categorical", domain.ScoreValueTypeCategorical, true},
		{"invalid", domain.ScoreValueType("INVALID"), false},
		{"empty", domain.ScoreValueType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.valueType.IsValid())
		})
	}
}

func TestScore_Validate(t *testing.T) {
	validScore := domain.Score{
		ID:        testutil.NewUUID(),
		Name:      "quality",
		Value:     0.95,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
	}

	tests := []struct {
		name    string
		modify  func(*domain.Score)
		wantErr error
	}{
		{
			name:    "valid score",
			modify:  func(s *domain.Score) {},
			wantErr: nil,
		},
		{
			name:    "missing name",
			modify:  func(s *domain.Score) { s.Name = "" },
			wantErr: domain.ErrScoreNameRequired,
		},
		{
			name: "with trace ID",
			modify: func(s *domain.Score) {
				s.TraceID = testutil.StringPtr(testutil.NewUUID())
			},
			wantErr: nil,
		},
		{
			name: "with observation ID",
			modify: func(s *domain.Score) {
				s.ObservationID = testutil.StringPtr(testutil.NewUUID())
			},
			wantErr: nil,
		},
		{
			name: "boolean value",
			modify: func(s *domain.Score) {
				s.Value = true
				s.ValueType = domain.ScoreValueTypeBoolean
			},
			wantErr: nil,
		},
		{
			name: "categorical value",
			modify: func(s *domain.Score) {
				s.Value = "positive"
				s.ValueType = domain.ScoreValueTypeCategorical
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := validScore // copy
			tt.modify(&score)

			err := score.Validate()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestScore_NumericValue(t *testing.T) {
	tests := []struct {
		name     string
		score    domain.Score
		expected float64
		ok       bool
	}{
		{
			name:     "float64 value",
			score:    domain.Score{Value: 0.95, ValueType: domain.ScoreValueTypeNumeric},
			expected: 0.95,
			ok:       true,
		},
		{
			name:     "float32 value",
			score:    domain.Score{Value: float32(1.5), ValueType: domain.ScoreValueTypeNumeric},
			expected: 1.5,
			ok:       true,
		},
		{
			name:     "int value",
			score:    domain.Score{Value: 5, ValueType: domain.ScoreValueTypeNumeric},
			expected: 5.0,
			ok:       true,
		},
		{
			name:     "int64 value",
			score:    domain.Score{Value: int64(100), ValueType: domain.ScoreValueTypeNumeric},
			expected: 100.0,
			ok:       true,
		},
		{
			name:     "non-numeric value (string)",
			score:    domain.Score{Value: "text", ValueType: domain.ScoreValueTypeCategorical},
			expected: 0,
			ok:       false,
		},
		{
			name:     "non-numeric value (bool)",
			score:    domain.Score{Value: true, ValueType: domain.ScoreValueTypeBoolean},
			expected: 0,
			ok:       false,
		},
		{
			name:     "nil value",
			score:    domain.Score{Value: nil, ValueType: domain.ScoreValueTypeNumeric},
			expected: 0,
			ok:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, ok := tt.score.NumericValue()
			assert.Equal(t, tt.ok, ok)
			if ok {
				assert.InDelta(t, tt.expected, val, 0.0001)
			}
		})
	}
}

func TestScore_BooleanValue(t *testing.T) {
	tests := []struct {
		name     string
		score    domain.Score
		expected bool
		ok       bool
	}{
		{
			name:     "true value",
			score:    domain.Score{Value: true, ValueType: domain.ScoreValueTypeBoolean},
			expected: true,
			ok:       true,
		},
		{
			name:     "false value",
			score:    domain.Score{Value: false, ValueType: domain.ScoreValueTypeBoolean},
			expected: false,
			ok:       true,
		},
		{
			name:     "non-boolean value",
			score:    domain.Score{Value: 0.5, ValueType: domain.ScoreValueTypeNumeric},
			expected: false,
			ok:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, ok := tt.score.BooleanValue()
			assert.Equal(t, tt.ok, ok)
			if ok {
				assert.Equal(t, tt.expected, val)
			}
		})
	}
}

func TestScore_CategoricalValue(t *testing.T) {
	tests := []struct {
		name     string
		score    domain.Score
		expected string
		ok       bool
	}{
		{
			name:     "string value",
			score:    domain.Score{Value: "positive", ValueType: domain.ScoreValueTypeCategorical},
			expected: "positive",
			ok:       true,
		},
		{
			name:     "empty string value",
			score:    domain.Score{Value: "", ValueType: domain.ScoreValueTypeCategorical},
			expected: "",
			ok:       true,
		},
		{
			name:     "non-string value (numeric)",
			score:    domain.Score{Value: 0.5, ValueType: domain.ScoreValueTypeNumeric},
			expected: "",
			ok:       false,
		},
		{
			name:     "non-string value (bool)",
			score:    domain.Score{Value: true, ValueType: domain.ScoreValueTypeBoolean},
			expected: "",
			ok:       false,
		},
		{
			name:     "nil value",
			score:    domain.Score{Value: nil, ValueType: domain.ScoreValueTypeCategorical},
			expected: "",
			ok:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, ok := tt.score.CategoricalValue()
			assert.Equal(t, tt.ok, ok)
			if ok {
				assert.Equal(t, tt.expected, val)
			}
		})
	}
}

func TestNewScore(t *testing.T) {
	name := "accuracy"
	value := 0.92
	traceID := testutil.NewUUID()

	score := domain.NewScore(name, value, &traceID, nil)

	assert.NotEmpty(t, score.ID)
	assert.Equal(t, name, score.Name)
	assert.Equal(t, value, score.Value)
	assert.Equal(t, &traceID, score.TraceID)
	assert.Nil(t, score.ObservationID)
	assert.Equal(t, domain.ScoreValueTypeNumeric, score.ValueType)
	assert.Equal(t, domain.ScoreSourceAPI, score.Source)
}
