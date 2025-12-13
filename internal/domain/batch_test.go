package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEventType_IsValid(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		want      bool
	}{
		{
			name:      "trace is valid",
			eventType: EventTypeTrace,
			want:      true,
		},
		{
			name:      "observation is valid",
			eventType: EventTypeObservation,
			want:      true,
		},
		{
			name:      "score is valid",
			eventType: EventTypeScore,
			want:      true,
		},
		{
			name:      "empty string is invalid",
			eventType: EventType(""),
			want:      false,
		},
		{
			name:      "unknown type is invalid",
			eventType: EventType("unknown"),
			want:      false,
		},
		{
			name:      "uppercase TRACE is invalid",
			eventType: EventType("TRACE"),
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.eventType.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestEventType_String(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		want      string
	}{
		{
			name:      "trace returns trace",
			eventType: EventTypeTrace,
			want:      "trace",
		},
		{
			name:      "observation returns observation",
			eventType: EventTypeObservation,
			want:      "observation",
		},
		{
			name:      "score returns score",
			eventType: EventTypeScore,
			want:      "score",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.eventType.String()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBatchEvent_Validate(t *testing.T) {
	tests := []struct {
		name    string
		event   BatchEvent
		wantErr error
	}{
		{
			name: "valid trace event",
			event: BatchEvent{
				Type: EventTypeTrace,
				Body: map[string]any{"name": "test-trace"},
			},
			wantErr: nil,
		},
		{
			name: "valid observation event",
			event: BatchEvent{
				Type: EventTypeObservation,
				Body: map[string]any{"name": "test-observation"},
			},
			wantErr: nil,
		},
		{
			name: "valid score event",
			event: BatchEvent{
				Type: EventTypeScore,
				Body: map[string]any{"name": "test-score", "value": 0.95},
			},
			wantErr: nil,
		},
		{
			name: "valid event with ID and timestamp",
			event: BatchEvent{
				Type: EventTypeTrace,
				ID:   "custom-id",
				Body: map[string]any{"name": "test"},
			},
			wantErr: nil,
		},
		{
			name: "invalid event type",
			event: BatchEvent{
				Type: EventType("invalid"),
				Body: map[string]any{"name": "test"},
			},
			wantErr: ErrInvalidEventType,
		},
		{
			name: "empty event type",
			event: BatchEvent{
				Type: EventType(""),
				Body: map[string]any{"name": "test"},
			},
			wantErr: ErrInvalidEventType,
		},
		{
			name: "missing body",
			event: BatchEvent{
				Type: EventTypeTrace,
				Body: nil,
			},
			wantErr: ErrEventBodyRequired,
		},
		{
			name: "valid type but nil body",
			event: BatchEvent{
				Type: EventTypeObservation,
			},
			wantErr: ErrEventBodyRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.event.Validate()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
