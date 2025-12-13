package domain_test

import (
	"testing"
	"time"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGraphExecution_Validate(t *testing.T) {
	valid := domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		GraphName: "research-agent",
		ThreadID:  "thread-123",
	}

	tests := []struct {
		name    string
		modify  func(*domain.GraphExecution)
		wantErr bool
	}{
		{
			name:    "valid execution",
			modify:  func(g *domain.GraphExecution) {},
			wantErr: false,
		},
		{
			name:    "missing ID",
			modify:  func(g *domain.GraphExecution) { g.ID = "" },
			wantErr: true,
		},
		{
			name:    "missing trace ID",
			modify:  func(g *domain.GraphExecution) { g.TraceID = "" },
			wantErr: true,
		},
		{
			name: "with initial state",
			modify: func(g *domain.GraphExecution) {
				g.InitialState = map[string]any{"messages": []string{}}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec := valid
			tt.modify(&exec)
			err := exec.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGraphExecution_AddNodeExecution(t *testing.T) {
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		GraphName: "test-graph",
	}

	nodeExec := domain.NodeExecution{
		ID:        testutil.NewUUID(),
		NodeName:  "call_model",
		StartedAt: testutil.NowUTC(),
	}

	exec.AddNodeExecution(nodeExec)

	require.Len(t, exec.NodeExecutions, 1)
	assert.Equal(t, "call_model", exec.NodeExecutions[0].NodeName)
}

func TestGraphExecution_AddCheckpoint(t *testing.T) {
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		GraphName: "test-graph",
	}

	checkpoint := domain.Checkpoint{
		ID:         testutil.NewUUID(),
		ThreadID:   "thread-123",
		StepNumber: 1,
		State:      map[string]any{"messages": []string{"hello"}},
	}

	exec.AddCheckpoint(checkpoint)

	require.Len(t, exec.Checkpoints, 1)
	assert.Equal(t, 1, exec.Checkpoints[0].StepNumber)
}

func TestGraphExecution_Duration(t *testing.T) {
	start := testutil.NowUTC()
	end := start.Add(10 * time.Second)

	tests := []struct {
		name     string
		exec     domain.GraphExecution
		expected time.Duration
	}{
		{
			name: "completed execution",
			exec: domain.GraphExecution{
				StartedAt: start,
				EndedAt:   &end,
			},
			expected: 10 * time.Second,
		},
		{
			name: "running execution",
			exec: domain.GraphExecution{
				StartedAt: start,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.exec.Duration())
		})
	}
}

func TestNodeExecution_Duration(t *testing.T) {
	start := testutil.NowUTC()
	end := start.Add(2 * time.Second)

	tests := []struct {
		name     string
		node     domain.NodeExecution
		expected time.Duration
	}{
		{
			name: "completed node",
			node: domain.NodeExecution{
				StartedAt: start,
				EndedAt:   &end,
			},
			expected: 2 * time.Second,
		},
		{
			name: "running node",
			node: domain.NodeExecution{
				StartedAt: start,
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.node.Duration())
		})
	}
}

func TestGraphExecution_Complete(t *testing.T) {
	exec := domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		GraphName: "test-graph",
		StartedAt: testutil.NowUTC(),
	}

	// Initially no final state or end time
	assert.Nil(t, exec.FinalState)
	assert.Nil(t, exec.EndedAt)

	finalState := map[string]any{
		"result":   "success",
		"messages": []string{"task completed"},
	}
	exec.Complete(finalState)

	// After completion
	assert.Equal(t, finalState, exec.FinalState)
	require.NotNil(t, exec.EndedAt)
	assert.True(t, exec.EndedAt.After(exec.StartedAt) || exec.EndedAt.Equal(exec.StartedAt))
}

func TestGraphExecution_Fail(t *testing.T) {
	exec := domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   testutil.NewUUID(),
		GraphName: "test-graph",
		StartedAt: testutil.NowUTC(),
	}

	// Initially no error or end time
	assert.Nil(t, exec.Error)
	assert.Nil(t, exec.EndedAt)

	errorMsg := "graph execution failed: timeout exceeded"
	exec.Fail(errorMsg)

	// After failure
	require.NotNil(t, exec.Error)
	assert.Equal(t, errorMsg, *exec.Error)
	require.NotNil(t, exec.EndedAt)
	assert.True(t, exec.EndedAt.After(exec.StartedAt) || exec.EndedAt.Equal(exec.StartedAt))
}

func TestNodeExecution_Complete(t *testing.T) {
	node := domain.NodeExecution{
		ID:        testutil.NewUUID(),
		NodeName:  "process_data",
		StartedAt: testutil.NowUTC(),
	}

	outputState := map[string]any{"result": "success"}
	node.Complete(outputState)

	assert.Equal(t, outputState, node.OutputState)
	require.NotNil(t, node.EndedAt)
}

func TestNodeExecution_Fail(t *testing.T) {
	node := domain.NodeExecution{
		ID:        testutil.NewUUID(),
		NodeName:  "process_data",
		StartedAt: testutil.NowUTC(),
	}

	errorMsg := "processing failed"
	node.Fail(errorMsg)

	require.NotNil(t, node.Error)
	assert.Equal(t, errorMsg, *node.Error)
	require.NotNil(t, node.EndedAt)
}

func TestStateDelta_String(t *testing.T) {
	delta := domain.StateDelta{
		Key:       "messages",
		Operation: "append",
		NewValue:  "new message",
	}

	str := delta.String()
	assert.Contains(t, str, "messages")
	assert.Contains(t, str, "append")
}

func TestCheckpoint_HasParent(t *testing.T) {
	tests := []struct {
		name       string
		checkpoint domain.Checkpoint
		expected   bool
	}{
		{
			name: "with parent",
			checkpoint: domain.Checkpoint{
				ParentID: testutil.StringPtr(testutil.NewUUID()),
			},
			expected: true,
		},
		{
			name: "without parent",
			checkpoint: domain.Checkpoint{
				ParentID: nil,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.checkpoint.HasParent())
		})
	}
}

func TestNewGraphExecution(t *testing.T) {
	traceID := testutil.NewUUID()
	graphName := "research-agent"
	threadID := "thread-456"
	initialState := map[string]any{"messages": []string{}}

	exec := domain.NewGraphExecution(traceID, graphName, threadID, initialState)

	assert.NotEmpty(t, exec.ID)
	assert.Equal(t, traceID, exec.TraceID)
	assert.Equal(t, graphName, exec.GraphName)
	assert.Equal(t, threadID, exec.ThreadID)
	assert.Equal(t, initialState, exec.InitialState)
	assert.False(t, exec.StartedAt.IsZero())
}

func TestNewNodeExecution(t *testing.T) {
	nodeName := "call_model"
	inputState := map[string]any{"prompt": "hello"}

	node := domain.NewNodeExecution(nodeName, inputState)

	assert.NotEmpty(t, node.ID)
	assert.Equal(t, nodeName, node.NodeName)
	assert.Equal(t, inputState, node.InputState)
	assert.False(t, node.StartedAt.IsZero())
}

func TestNewCheckpoint(t *testing.T) {
	threadID := "thread-123"
	stepNumber := 5
	state := map[string]any{"messages": []string{"hi"}}
	parentID := testutil.StringPtr(testutil.NewUUID())

	checkpoint := domain.NewCheckpoint(threadID, stepNumber, state, parentID)

	assert.NotEmpty(t, checkpoint.ID)
	assert.Equal(t, threadID, checkpoint.ThreadID)
	assert.Equal(t, stepNumber, checkpoint.StepNumber)
	assert.Equal(t, state, checkpoint.State)
	assert.Equal(t, parentID, checkpoint.ParentID)
	assert.False(t, checkpoint.CreatedAt.IsZero())
}
