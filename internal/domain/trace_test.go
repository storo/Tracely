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
