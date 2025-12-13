package domain_test

import (
	"testing"
	"time"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTraceStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status domain.TraceStatus
		valid  bool
	}{
		{"running", domain.TraceStatusRunning, true},
		{"completed", domain.TraceStatusCompleted, true},
		{"error", domain.TraceStatusError, true},
		{"invalid", domain.TraceStatus("INVALID"), false},
		{"empty", domain.TraceStatus(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.status.IsValid())
		})
	}
}

func TestTraceStatus_String(t *testing.T) {
	tests := []struct {
		status   domain.TraceStatus
		expected string
	}{
		{domain.TraceStatusRunning, "RUNNING"},
		{domain.TraceStatusCompleted, "COMPLETED"},
		{domain.TraceStatusError, "ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.status.String())
		})
	}
}

func TestTrace_Validate(t *testing.T) {
	validTrace := domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: testutil.NewUUID(),
		Name:      "test-trace",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}

	tests := []struct {
		name    string
		modify  func(*domain.Trace)
		wantErr error
	}{
		{
			name:    "valid trace",
			modify:  func(t *domain.Trace) {},
			wantErr: nil,
		},
		{
			name:    "missing ID",
			modify:  func(t *domain.Trace) { t.ID = "" },
			wantErr: domain.ErrTraceIDRequired,
		},
		{
			name:    "missing name",
			modify:  func(t *domain.Trace) { t.Name = "" },
			wantErr: domain.ErrTraceNameRequired,
		},
		{
			name: "with optional session ID",
			modify: func(t *domain.Trace) {
				t.SessionID = testutil.StringPtr("session-123")
			},
			wantErr: nil,
		},
		{
			name: "with optional user ID",
			modify: func(t *domain.Trace) {
				t.UserID = testutil.StringPtr("user-123")
			},
			wantErr: nil,
		},
		{
			name: "with metadata",
			modify: func(t *domain.Trace) {
				t.Metadata = map[string]any{"key": "value"}
			},
			wantErr: nil,
		},
		{
			name: "with tags",
			modify: func(t *domain.Trace) {
				t.Tags = []string{"tag1", "tag2"}
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trace := validTrace // copy
			tt.modify(&trace)

			err := trace.Validate()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTrace_IsRunning(t *testing.T) {
	tests := []struct {
		status   domain.TraceStatus
		expected bool
	}{
		{domain.TraceStatusRunning, true},
		{domain.TraceStatusCompleted, false},
		{domain.TraceStatusError, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			trace := domain.Trace{Status: tt.status}
			assert.Equal(t, tt.expected, trace.IsRunning())
		})
	}
}

func TestTrace_IsCompleted(t *testing.T) {
	tests := []struct {
		status   domain.TraceStatus
		expected bool
	}{
		{domain.TraceStatusRunning, false},
		{domain.TraceStatusCompleted, true},
		{domain.TraceStatusError, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			trace := domain.Trace{Status: tt.status}
			assert.Equal(t, tt.expected, trace.IsCompleted())
		})
	}
}

func TestTrace_HasError(t *testing.T) {
	tests := []struct {
		status   domain.TraceStatus
		expected bool
	}{
		{domain.TraceStatusRunning, false},
		{domain.TraceStatusCompleted, false},
		{domain.TraceStatusError, true},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			trace := domain.Trace{Status: tt.status}
			assert.Equal(t, tt.expected, trace.HasError())
		})
	}
}

func TestTrace_Complete(t *testing.T) {
	trace := domain.Trace{
		ID:        testutil.NewUUID(),
		Name:      "test-trace",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}

	output := map[string]any{"result": "success"}
	trace.Complete(output)

	assert.Equal(t, domain.TraceStatusCompleted, trace.Status)
	assert.Equal(t, output, trace.Output)
	require.NotNil(t, trace.EndedAt)
	assert.True(t, trace.EndedAt.After(trace.StartedAt) || trace.EndedAt.Equal(trace.StartedAt))
}

func TestTrace_Fail(t *testing.T) {
	trace := domain.Trace{
		ID:        testutil.NewUUID(),
		Name:      "test-trace",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}

	errorMsg := "something went wrong"
	trace.Fail(errorMsg)

	assert.Equal(t, domain.TraceStatusError, trace.Status)
	require.NotNil(t, trace.EndedAt)
	require.NotNil(t, trace.Metadata)
	assert.Equal(t, errorMsg, trace.Metadata["error"])
}

func TestTrace_Duration(t *testing.T) {
	start := testutil.NowUTC()
	end := start.Add(5 * time.Second)

	tests := []struct {
		name     string
		trace    domain.Trace
		expected time.Duration
	}{
		{
			name: "completed trace",
			trace: domain.Trace{
				StartedAt: start,
				EndedAt:   &end,
			},
			expected: 5 * time.Second,
		},
		{
			name: "running trace (no end time)",
			trace: domain.Trace{
				StartedAt: start,
				EndedAt:   nil,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			duration := tt.trace.Duration()
			assert.Equal(t, tt.expected, duration)
		})
	}
}

func TestNewTrace(t *testing.T) {
	name := "my-trace"
	projectID := testutil.NewUUID()
	input := map[string]any{"prompt": "hello"}
	metadata := map[string]any{"model": "gpt-4"}
	sessionID := testutil.StringPtr("session-123")
	userID := testutil.StringPtr("user-456")
	tags := []string{"prod", "v1"}

	trace := domain.NewTrace(
		name,
		projectID,
		domain.WithInput(input),
		domain.WithMetadata(metadata),
		domain.WithSessionID(sessionID),
		domain.WithUserID(userID),
		domain.WithTags(tags),
	)

	assert.NotEmpty(t, trace.ID)
	assert.Equal(t, name, trace.Name)
	assert.Equal(t, projectID, trace.ProjectID)
	assert.Equal(t, input, trace.Input)
	assert.Equal(t, metadata, trace.Metadata)
	assert.Equal(t, sessionID, trace.SessionID)
	assert.Equal(t, userID, trace.UserID)
	assert.Equal(t, tags, trace.Tags)
	assert.Equal(t, domain.TraceStatusRunning, trace.Status)
	assert.False(t, trace.StartedAt.IsZero())
	assert.Nil(t, trace.EndedAt)
}

func TestNewTrace_MinimalArgs(t *testing.T) {
	trace := domain.NewTrace("simple-trace", "project-id")

	assert.NotEmpty(t, trace.ID)
	assert.Equal(t, "simple-trace", trace.Name)
	assert.Equal(t, "project-id", trace.ProjectID)
	assert.Equal(t, domain.TraceStatusRunning, trace.Status)
	assert.False(t, trace.StartedAt.IsZero())
}

func TestTraceOption_WithInput(t *testing.T) {
	input := map[string]any{"prompt": "hello world", "tokens": 100}

	trace := domain.NewTrace("test", "proj-id", domain.WithInput(input))

	assert.Equal(t, input, trace.Input)
	assert.Equal(t, "hello world", trace.Input["prompt"])
	assert.Equal(t, 100, trace.Input["tokens"])
}

func TestTraceOption_WithInput_Nil(t *testing.T) {
	trace := domain.NewTrace("test", "proj-id", domain.WithInput(nil))

	assert.Nil(t, trace.Input)
}

func TestTraceOption_WithMetadata(t *testing.T) {
	metadata := map[string]any{
		"model":       "gpt-4",
		"temperature": 0.7,
		"nested":      map[string]any{"key": "value"},
	}

	trace := domain.NewTrace("test", "proj-id", domain.WithMetadata(metadata))

	assert.Equal(t, metadata, trace.Metadata)
	assert.Equal(t, "gpt-4", trace.Metadata["model"])
	assert.Equal(t, 0.7, trace.Metadata["temperature"])
}

func TestTraceOption_WithMetadata_Nil(t *testing.T) {
	trace := domain.NewTrace("test", "proj-id", domain.WithMetadata(nil))

	assert.Nil(t, trace.Metadata)
}

func TestTraceOption_WithSessionID(t *testing.T) {
	sessionID := testutil.StringPtr("session-abc-123")

	trace := domain.NewTrace("test", "proj-id", domain.WithSessionID(sessionID))

	require.NotNil(t, trace.SessionID)
	assert.Equal(t, "session-abc-123", *trace.SessionID)
}

func TestTraceOption_WithSessionID_Nil(t *testing.T) {
	trace := domain.NewTrace("test", "proj-id", domain.WithSessionID(nil))

	assert.Nil(t, trace.SessionID)
}

func TestTraceOption_WithUserID(t *testing.T) {
	userID := testutil.StringPtr("user-xyz-456")

	trace := domain.NewTrace("test", "proj-id", domain.WithUserID(userID))

	require.NotNil(t, trace.UserID)
	assert.Equal(t, "user-xyz-456", *trace.UserID)
}

func TestTraceOption_WithUserID_Nil(t *testing.T) {
	trace := domain.NewTrace("test", "proj-id", domain.WithUserID(nil))

	assert.Nil(t, trace.UserID)
}

func TestTraceOption_WithTags(t *testing.T) {
	tags := []string{"production", "v2", "llm"}

	trace := domain.NewTrace("test", "proj-id", domain.WithTags(tags))

	assert.Equal(t, tags, trace.Tags)
	assert.Len(t, trace.Tags, 3)
	assert.Contains(t, trace.Tags, "production")
	assert.Contains(t, trace.Tags, "v2")
	assert.Contains(t, trace.Tags, "llm")
}

func TestTraceOption_WithTags_Empty(t *testing.T) {
	trace := domain.NewTrace("test", "proj-id", domain.WithTags([]string{}))

	assert.Empty(t, trace.Tags)
}

func TestTraceOption_WithTags_Nil(t *testing.T) {
	trace := domain.NewTrace("test", "proj-id", domain.WithTags(nil))

	assert.Nil(t, trace.Tags)
}

func TestTraceOption_Composition(t *testing.T) {
	// Test that multiple options can be composed and don't interfere with each other
	input := map[string]any{"query": "test"}
	metadata := map[string]any{"model": "claude"}
	sessionID := testutil.StringPtr("sess-1")
	userID := testutil.StringPtr("user-1")
	tags := []string{"test", "unit"}

	// Apply options in different orders
	trace1 := domain.NewTrace("test", "proj",
		domain.WithInput(input),
		domain.WithMetadata(metadata),
		domain.WithSessionID(sessionID),
		domain.WithUserID(userID),
		domain.WithTags(tags),
	)

	trace2 := domain.NewTrace("test", "proj",
		domain.WithTags(tags),
		domain.WithUserID(userID),
		domain.WithSessionID(sessionID),
		domain.WithMetadata(metadata),
		domain.WithInput(input),
	)

	// Both should have same values regardless of option order
	assert.Equal(t, trace1.Input, trace2.Input)
	assert.Equal(t, trace1.Metadata, trace2.Metadata)
	assert.Equal(t, *trace1.SessionID, *trace2.SessionID)
	assert.Equal(t, *trace1.UserID, *trace2.UserID)
	assert.Equal(t, trace1.Tags, trace2.Tags)
}
