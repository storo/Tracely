package sqlite_test

import (
	"context"
	"testing"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
	"github.com/storo/tracely/internal/repository/sqlite"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupGraphTestDB(t *testing.T) (*sqlite.DB, *sqlite.GraphExecutionRepository, string) {
	t.Helper()
	db, err := sqlite.NewDB(testutil.UniqueMemoryDSN())
	require.NoError(t, err)

	err = db.RunMigrations()
	require.NoError(t, err)

	// Create a test project
	_, err = db.Exec(`
		INSERT INTO projects (id, name, created_at, updated_at)
		VALUES ('test-project', 'Test Project', datetime('now'), datetime('now'))
	`)
	require.NoError(t, err)

	// Create a test trace
	traceID := testutil.NewUUID()
	_, err = db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'test-trace', 'RUNNING', datetime('now'))
	`, traceID)
	require.NoError(t, err)

	repo := sqlite.NewGraphExecutionRepository(db)

	t.Cleanup(func() { db.Close() })

	return db, repo, traceID
}

func TestGraphExecutionRepository_Create(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	exec := &domain.GraphExecution{
		ID:              testutil.NewUUID(),
		TraceID:         traceID,
		GraphName:       "chat-agent",
		ThreadID:        "thread-123",
		InitialState:    map[string]any{"messages": []any{}},
		GraphDefinition: map[string]any{"nodes": []any{"start", "agent", "end"}},
		StartedAt:       testutil.NowUTC(),
	}

	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Verify persisted
	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	assert.Equal(t, exec.GraphName, found.GraphName)
	assert.Equal(t, exec.ThreadID, found.ThreadID)
	assert.NotNil(t, found.InitialState)
	assert.NotNil(t, found.GraphDefinition)
}

func TestGraphExecutionRepository_Create_Complete(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	now := testutil.NowUTC()
	exec := &domain.GraphExecution{
		ID:           testutil.NewUUID(),
		TraceID:      traceID,
		GraphName:    "completed-graph",
		ThreadID:     "thread-456",
		InitialState: map[string]any{"input": "hello"},
		FinalState:   map[string]any{"output": "world"},
		StartedAt:    now,
		EndedAt:      &now,
	}

	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	require.NotNil(t, found.EndedAt)
	assert.NotNil(t, found.FinalState)
}

func TestGraphExecutionRepository_Create_WithError(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	errorMsg := "Node 'agent' failed: timeout"
	now := testutil.NowUTC()
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "failed-graph",
		ThreadID:  "thread-789",
		StartedAt: now,
		EndedAt:   &now,
		Error:     &errorMsg,
	}

	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	require.NotNil(t, found.Error)
	assert.Equal(t, errorMsg, *found.Error)
}

func TestGraphExecutionRepository_GetByID_NotFound(t *testing.T) {
	_, repo, _ := setupGraphTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestGraphExecutionRepository_GetByTraceID(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "trace-graph",
		ThreadID:  "thread-abc",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	found, err := repo.GetByTraceID(ctx, traceID)
	require.NoError(t, err)
	assert.Equal(t, exec.ID, found.ID)
	assert.Equal(t, exec.GraphName, found.GraphName)
}

func TestGraphExecutionRepository_GetByTraceID_NotFound(t *testing.T) {
	_, repo, _ := setupGraphTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByTraceID(ctx, "nonexistent-trace")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestGraphExecutionRepository_Update(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	exec := &domain.GraphExecution{
		ID:           testutil.NewUUID(),
		TraceID:      traceID,
		GraphName:    "update-graph",
		ThreadID:     "thread-update",
		InitialState: map[string]any{"step": 0},
		StartedAt:    testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Update with completion
	now := testutil.NowUTC()
	exec.FinalState = map[string]any{"step": 3, "result": "success"}
	exec.EndedAt = &now

	err = repo.Update(ctx, exec)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	require.NotNil(t, found.EndedAt)
	assert.NotNil(t, found.FinalState)
	assert.Equal(t, "success", found.FinalState["result"])
}

func TestGraphExecutionRepository_Delete(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "delete-graph",
		ThreadID:  "thread-delete",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	err = repo.Delete(ctx, exec.ID)
	require.NoError(t, err)

	_, err = repo.GetByID(ctx, exec.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestGraphExecutionRepository_SaveCheckpoint(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "checkpoint-graph",
		ThreadID:  "thread-cp",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Save checkpoint
	checkpoint := &domain.Checkpoint{
		ID:         testutil.NewUUID(),
		ThreadID:   exec.ThreadID,
		StepNumber: 1,
		State:      map[string]any{"messages": []any{"hello"}},
		Metadata:   map[string]any{"node": "agent"},
		CreatedAt:  testutil.NowUTC(),
	}

	err = repo.SaveCheckpoint(ctx, exec.ID, checkpoint)
	require.NoError(t, err)

	// Verify
	checkpoints, err := repo.GetCheckpoints(ctx, exec.ID)
	require.NoError(t, err)
	require.Len(t, checkpoints, 1)
	assert.Equal(t, checkpoint.ID, checkpoints[0].ID)
	assert.Equal(t, 1, checkpoints[0].StepNumber)
}

func TestGraphExecutionRepository_SaveCheckpoint_WithParent(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "parent-checkpoint-graph",
		ThreadID:  "thread-parent",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Save parent checkpoint
	parent := &domain.Checkpoint{
		ID:         testutil.NewUUID(),
		ThreadID:   exec.ThreadID,
		StepNumber: 1,
		State:      map[string]any{"step": 1},
		CreatedAt:  testutil.NowUTC(),
	}
	err = repo.SaveCheckpoint(ctx, exec.ID, parent)
	require.NoError(t, err)

	// Save child checkpoint
	child := &domain.Checkpoint{
		ID:         testutil.NewUUID(),
		ThreadID:   exec.ThreadID,
		StepNumber: 2,
		State:      map[string]any{"step": 2},
		ParentID:   &parent.ID,
		CreatedAt:  testutil.NowUTC(),
	}
	err = repo.SaveCheckpoint(ctx, exec.ID, child)
	require.NoError(t, err)

	// Verify
	checkpoints, err := repo.GetCheckpoints(ctx, exec.ID)
	require.NoError(t, err)
	require.Len(t, checkpoints, 2)

	// Find child checkpoint
	var foundChild *domain.Checkpoint
	for i := range checkpoints {
		if checkpoints[i].ID == child.ID {
			foundChild = &checkpoints[i]
			break
		}
	}
	require.NotNil(t, foundChild)
	require.NotNil(t, foundChild.ParentID)
	assert.Equal(t, parent.ID, *foundChild.ParentID)
}

func TestGraphExecutionRepository_GetCheckpoints_Empty(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "empty-checkpoint-graph",
		ThreadID:  "thread-empty",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	checkpoints, err := repo.GetCheckpoints(ctx, exec.ID)
	require.NoError(t, err)
	assert.Len(t, checkpoints, 0)
}

func TestGraphExecutionRepository_AddNodeExecution(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "node-exec-graph",
		ThreadID:  "thread-node",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Add node execution
	node := &domain.NodeExecution{
		ID:         testutil.NewUUID(),
		NodeName:   "agent",
		InputState: map[string]any{"messages": []any{"hello"}},
		StartedAt:  testutil.NowUTC(),
	}

	err = repo.AddNodeExecution(ctx, exec.ID, node)
	require.NoError(t, err)

	// Verify by fetching graph execution with nodes
	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	require.Len(t, found.NodeExecutions, 1)
	assert.Equal(t, "agent", found.NodeExecutions[0].NodeName)
}

func TestGraphExecutionRepository_AddNodeExecution_WithCompletion(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "complete-node-graph",
		ThreadID:  "thread-complete",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Add completed node execution
	now := testutil.NowUTC()
	node := &domain.NodeExecution{
		ID:          testutil.NewUUID(),
		NodeName:    "tool",
		InputState:  map[string]any{"query": "search"},
		OutputState: map[string]any{"result": "found"},
		StateDeltas: []domain.StateDelta{
			{Key: "result", Operation: "set", NewValue: "found"},
		},
		StartedAt: now,
		EndedAt:   &now,
	}

	err = repo.AddNodeExecution(ctx, exec.ID, node)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	require.Len(t, found.NodeExecutions, 1)
	require.NotNil(t, found.NodeExecutions[0].EndedAt)
	assert.NotNil(t, found.NodeExecutions[0].OutputState)
}

func TestGraphExecutionRepository_AddNodeExecution_WithError(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "error-node-graph",
		ThreadID:  "thread-error",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Add failed node execution
	errorMsg := "API rate limit exceeded"
	now := testutil.NowUTC()
	node := &domain.NodeExecution{
		ID:        testutil.NewUUID(),
		NodeName:  "api-call",
		StartedAt: now,
		EndedAt:   &now,
		Error:     &errorMsg,
	}

	err = repo.AddNodeExecution(ctx, exec.ID, node)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	require.Len(t, found.NodeExecutions, 1)
	require.NotNil(t, found.NodeExecutions[0].Error)
	assert.Equal(t, errorMsg, *found.NodeExecutions[0].Error)
}

func TestGraphExecutionRepository_MultipleNodeExecutions(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "multi-node-graph",
		ThreadID:  "thread-multi",
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Add multiple nodes
	nodes := []string{"start", "agent", "tool", "end"}
	for _, nodeName := range nodes {
		node := &domain.NodeExecution{
			ID:        testutil.NewUUID(),
			NodeName:  nodeName,
			StartedAt: testutil.NowUTC(),
		}
		err = repo.AddNodeExecution(ctx, exec.ID, node)
		require.NoError(t, err)
	}

	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	assert.Len(t, found.NodeExecutions, 4)
}

func TestGraphExecutionRepository_List_NoFilter(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create a second trace
	traceID2 := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'trace-2', 'RUNNING', datetime('now'))
	`, traceID2)
	require.NoError(t, err)

	// Create graph executions for both traces
	for i, tid := range []string{traceID, traceID2} {
		exec := &domain.GraphExecution{
			ID:        testutil.NewUUID(),
			TraceID:   tid,
			GraphName: "graph-" + string(rune('a'+i)),
			ThreadID:  "thread-" + string(rune('a'+i)),
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, exec)
		require.NoError(t, err)
	}

	// List all
	executions, err := repo.List(ctx, repository.GraphExecutionFilter{})
	require.NoError(t, err)
	assert.Len(t, executions, 2)
}

func TestGraphExecutionRepository_List_WithProjectIDFilter(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create another project with a trace
	_, err := db.Exec(`
		INSERT INTO projects (id, name, created_at, updated_at)
		VALUES ('other-project', 'Other Project', datetime('now'), datetime('now'))
	`)
	require.NoError(t, err)

	otherTraceID := testutil.NewUUID()
	_, err = db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'other-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create graph for test-project
	exec1 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "test-graph",
		ThreadID:  "thread-test",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec1)
	require.NoError(t, err)

	// Create graph for other-project
	exec2 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   otherTraceID,
		GraphName: "other-graph",
		ThreadID:  "thread-other",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec2)
	require.NoError(t, err)

	// Filter by project ID
	projectID := "test-project"
	executions, err := repo.List(ctx, repository.GraphExecutionFilter{ProjectID: &projectID})
	require.NoError(t, err)
	assert.Len(t, executions, 1)
	assert.Equal(t, "test-graph", executions[0].GraphName)
}

func TestGraphExecutionRepository_List_WithHasErrorFilter(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create a second trace for the error graph
	traceID2 := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'trace-2', 'RUNNING', datetime('now'))
	`, traceID2)
	require.NoError(t, err)

	// Create graph without error
	exec1 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "success-graph",
		ThreadID:  "thread-success",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec1)
	require.NoError(t, err)

	// Create graph with error
	errorMsg := "Graph execution failed"
	exec2 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID2,
		GraphName: "error-graph",
		ThreadID:  "thread-error",
		StartedAt: testutil.NowUTC(),
		Error:     &errorMsg,
	}
	err = repo.Create(ctx, exec2)
	require.NoError(t, err)

	// Filter for graphs with errors
	hasError := true
	executions, err := repo.List(ctx, repository.GraphExecutionFilter{HasError: &hasError})
	require.NoError(t, err)
	assert.Len(t, executions, 1)
	assert.Equal(t, "error-graph", executions[0].GraphName)

	// Filter for graphs without errors
	noError := false
	executions, err = repo.List(ctx, repository.GraphExecutionFilter{HasError: &noError})
	require.NoError(t, err)
	assert.Len(t, executions, 1)
	assert.Equal(t, "success-graph", executions[0].GraphName)
}

func TestGraphExecutionRepository_List_WithGraphNameFilter(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create a second trace
	traceID2 := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'trace-2', 'RUNNING', datetime('now'))
	`, traceID2)
	require.NoError(t, err)

	// Create graphs with different names
	exec1 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "chat-agent",
		ThreadID:  "thread-chat",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec1)
	require.NoError(t, err)

	exec2 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID2,
		GraphName: "search-agent",
		ThreadID:  "thread-search",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec2)
	require.NoError(t, err)

	// Filter by graph name (partial match)
	graphName := "chat"
	executions, err := repo.List(ctx, repository.GraphExecutionFilter{GraphName: &graphName})
	require.NoError(t, err)
	assert.Len(t, executions, 1)
	assert.Equal(t, "chat-agent", executions[0].GraphName)
}

func TestGraphExecutionRepository_Count_NoFilter(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create a second trace
	traceID2 := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'trace-2', 'RUNNING', datetime('now'))
	`, traceID2)
	require.NoError(t, err)

	// Create graph executions
	for i, tid := range []string{traceID, traceID2} {
		exec := &domain.GraphExecution{
			ID:        testutil.NewUUID(),
			TraceID:   tid,
			GraphName: "graph-" + string(rune('a'+i)),
			ThreadID:  "thread-" + string(rune('a'+i)),
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, exec)
		require.NoError(t, err)
	}

	// Count all
	count, err := repo.Count(ctx, repository.GraphExecutionFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
}

func TestGraphExecutionRepository_Count_WithProjectIDFilter(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create another project with a trace
	_, err := db.Exec(`
		INSERT INTO projects (id, name, created_at, updated_at)
		VALUES ('other-project', 'Other Project', datetime('now'), datetime('now'))
	`)
	require.NoError(t, err)

	otherTraceID := testutil.NewUUID()
	_, err = db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'other-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create graphs for both projects
	exec1 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		GraphName: "test-graph",
		ThreadID:  "thread-test",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec1)
	require.NoError(t, err)

	exec2 := &domain.GraphExecution{
		ID:        testutil.NewUUID(),
		TraceID:   otherTraceID,
		GraphName: "other-graph",
		ThreadID:  "thread-other",
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, exec2)
	require.NoError(t, err)

	// Count by project ID
	projectID := "test-project"
	count, err := repo.Count(ctx, repository.GraphExecutionFilter{ProjectID: &projectID})
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestGraphExecutionRepository_Update_NotFound(t *testing.T) {
	_, repo, _ := setupGraphTestDB(t)
	ctx := context.Background()

	exec := &domain.GraphExecution{
		ID:        "nonexistent-id",
		TraceID:   "trace-123",
		GraphName: "test",
		ThreadID:  "thread-123",
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Update(ctx, exec)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestGraphExecutionRepository_Delete_NotFound(t *testing.T) {
	_, repo, _ := setupGraphTestDB(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestGraphExecutionRepository_Count_WithAllFilters(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create additional traces
	traceID2 := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'trace-2', 'RUNNING', datetime('now'))
	`, traceID2)
	require.NoError(t, err)

	traceID3 := testutil.NewUUID()
	_, err = db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'trace-3', 'RUNNING', datetime('now'))
	`, traceID3)
	require.NoError(t, err)

	// Create graph executions with various attributes
	errorMsg := "failed"
	executions := []*domain.GraphExecution{
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			GraphName: "chat-agent",
			ThreadID:  "thread-1",
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID2,
			GraphName: "search-agent",
			ThreadID:  "thread-2",
			StartedAt: testutil.NowUTC(),
			Error:     &errorMsg,
		},
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID3,
			GraphName: "chat-agent",
			ThreadID:  "thread-3",
			StartedAt: testutil.NowUTC(),
		},
	}

	for _, exec := range executions {
		err := repo.Create(ctx, exec)
		require.NoError(t, err)
	}

	t.Run("filter by trace ID", func(t *testing.T) {
		count, err := repo.Count(ctx, repository.GraphExecutionFilter{TraceID: &traceID})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("filter by graph name", func(t *testing.T) {
		graphName := "chat"
		count, err := repo.Count(ctx, repository.GraphExecutionFilter{GraphName: &graphName})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("filter by has error", func(t *testing.T) {
		hasError := true
		count, err := repo.Count(ctx, repository.GraphExecutionFilter{HasError: &hasError})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("filter by no error", func(t *testing.T) {
		hasError := false
		count, err := repo.Count(ctx, repository.GraphExecutionFilter{HasError: &hasError})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("combined filters", func(t *testing.T) {
		graphName := "chat"
		hasError := false
		count, err := repo.Count(ctx, repository.GraphExecutionFilter{
			GraphName: &graphName,
			HasError:  &hasError,
		})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("no matches", func(t *testing.T) {
		graphName := "nonexistent"
		count, err := repo.Count(ctx, repository.GraphExecutionFilter{GraphName: &graphName})
		require.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})
}

func TestGraphExecutionRepository_List_WithPagination(t *testing.T) {
	db, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create additional traces for multiple graph executions
	traceIDs := []string{traceID}
	for i := 0; i < 4; i++ {
		tid := testutil.NewUUID()
		_, err := db.Exec(`
			INSERT INTO traces (id, project_id, name, status, started_at)
			VALUES (?, 'test-project', ?, 'RUNNING', datetime('now'))
		`, tid, "trace-"+string(rune('a'+i)))
		require.NoError(t, err)
		traceIDs = append(traceIDs, tid)
	}

	// Create 5 graph executions
	for i, tid := range traceIDs {
		exec := &domain.GraphExecution{
			ID:        testutil.NewUUID(),
			TraceID:   tid,
			GraphName: "graph-" + string(rune('a'+i)),
			ThreadID:  "thread-" + string(rune('a'+i)),
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, exec)
		require.NoError(t, err)
	}

	t.Run("first page", func(t *testing.T) {
		executions, err := repo.List(ctx, repository.GraphExecutionFilter{Limit: 2, Offset: 0})
		require.NoError(t, err)
		assert.Len(t, executions, 2)
	})

	t.Run("second page", func(t *testing.T) {
		executions, err := repo.List(ctx, repository.GraphExecutionFilter{Limit: 2, Offset: 2})
		require.NoError(t, err)
		assert.Len(t, executions, 2)
	})

	t.Run("last page", func(t *testing.T) {
		executions, err := repo.List(ctx, repository.GraphExecutionFilter{Limit: 2, Offset: 4})
		require.NoError(t, err)
		assert.Len(t, executions, 1)
	})
}

func TestGraphExecutionRepository_Update_WithAllFields(t *testing.T) {
	_, repo, traceID := setupGraphTestDB(t)
	ctx := context.Background()

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:           testutil.NewUUID(),
		TraceID:      traceID,
		GraphName:    "complete-update-graph",
		ThreadID:     "thread-complete-update",
		InitialState: map[string]any{"input": "hello"},
		StartedAt:    testutil.NowUTC(),
	}
	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	// Update with all fields
	now := testutil.NowUTC()
	errorMsg := "Graph execution failed after retries"
	exec.FinalState = map[string]any{"output": "error"}
	exec.GraphDefinition = map[string]any{"nodes": []string{"start", "end"}}
	exec.EndedAt = &now
	exec.Error = &errorMsg

	err = repo.Update(ctx, exec)
	require.NoError(t, err)

	// Verify all fields
	found, err := repo.GetByID(ctx, exec.ID)
	require.NoError(t, err)
	assert.NotNil(t, found.FinalState)
	assert.NotNil(t, found.GraphDefinition)
	require.NotNil(t, found.EndedAt)
	require.NotNil(t, found.Error)
	assert.Equal(t, errorMsg, *found.Error)
}
