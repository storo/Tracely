package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
	"github.com/storo/tracely/internal/repository/sqlite"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupObservationTestDB(t *testing.T) (*sqlite.DB, *sqlite.ObservationRepository, string) {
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

	repo := sqlite.NewObservationRepository(db)

	t.Cleanup(func() { db.Close() })

	return db, repo, traceID
}

func TestObservationRepository_Create_Span(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	obs := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "test-span",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
		Input:     map[string]any{"query": "test"},
		Metadata:  map[string]any{"version": "1.0"},
	}

	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	// Verify persisted
	found, err := repo.GetByID(ctx, obs.ID)
	require.NoError(t, err)
	assert.Equal(t, obs.Name, found.Name)
	assert.Equal(t, obs.Type, found.Type)
	assert.Equal(t, obs.Level, found.Level)
	assert.Equal(t, "test", found.Input["query"])
	assert.Equal(t, "1.0", found.Metadata["version"])
}

func TestObservationRepository_Create_Generation(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	model := "gpt-4"
	totalCost := 0.05
	obs := &domain.Observation{
		ID:              testutil.NewUUID(),
		TraceID:         traceID,
		Type:            domain.ObservationTypeGeneration,
		Name:            "llm-call",
		Level:           domain.ObservationLevelInfo,
		Model:           &model,
		ModelParameters: map[string]any{"temperature": 0.7, "max_tokens": 1000},
		Usage: &domain.UsageMetrics{
			InputTokens:  100,
			OutputTokens: 50,
			TotalCost:    &totalCost,
		},
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, obs.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ObservationTypeGeneration, found.Type)
	require.NotNil(t, found.Model)
	assert.Equal(t, "gpt-4", *found.Model)
	require.NotNil(t, found.Usage)
	assert.Equal(t, 100, found.Usage.InputTokens)
	assert.Equal(t, 50, found.Usage.OutputTokens)
	assert.Equal(t, 0.7, found.ModelParameters["temperature"])
}

func TestObservationRepository_Create_WithParent(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create parent observation
	parent := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "parent-span",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, parent)
	require.NoError(t, err)

	// Create child observation
	child := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		ParentID:  &parent.ID,
		Type:      domain.ObservationTypeSpan,
		Name:      "child-span",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, child)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, child.ID)
	require.NoError(t, err)
	require.NotNil(t, found.ParentID)
	assert.Equal(t, parent.ID, *found.ParentID)
}

func TestObservationRepository_Create_WithLangGraphFields(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	graphNode := "process_node"
	checkpointID := "checkpoint-123"
	threadID := "thread-456"
	stepNumber := 3

	obs := &domain.Observation{
		ID:           testutil.NewUUID(),
		TraceID:      traceID,
		Type:         domain.ObservationTypeSpan,
		Name:         "graph-node-execution",
		Level:        domain.ObservationLevelInfo,
		StartedAt:    testutil.NowUTC(),
		GraphNode:    &graphNode,
		GraphState:   map[string]any{"messages": []any{"hello"}},
		CheckpointID: &checkpointID,
		ThreadID:     &threadID,
		StepNumber:   &stepNumber,
	}

	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, obs.ID)
	require.NoError(t, err)
	require.NotNil(t, found.GraphNode)
	assert.Equal(t, graphNode, *found.GraphNode)
	require.NotNil(t, found.CheckpointID)
	assert.Equal(t, checkpointID, *found.CheckpointID)
	require.NotNil(t, found.ThreadID)
	assert.Equal(t, threadID, *found.ThreadID)
	require.NotNil(t, found.StepNumber)
	assert.Equal(t, stepNumber, *found.StepNumber)
}

func TestObservationRepository_GetByID_NotFound(t *testing.T) {
	_, repo, _ := setupObservationTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestObservationRepository_GetByTraceID(t *testing.T) {
	db, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create another trace
	otherTraceID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create observations for first trace
	for i := 0; i < 3; i++ {
		obs := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "span-" + string(rune('a'+i)),
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC().Add(time.Duration(i) * time.Minute),
		}
		err := repo.Create(ctx, obs)
		require.NoError(t, err)
	}

	// Create observation for other trace
	other := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   otherTraceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "other-span",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, other)
	require.NoError(t, err)

	// Get observations for first trace
	observations, err := repo.GetByTraceID(ctx, traceID)
	require.NoError(t, err)
	assert.Len(t, observations, 3)
}

func TestObservationRepository_Update(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	obs := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "original-name",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	// Update
	obs.Name = "updated-name"
	obs.Level = domain.ObservationLevelWarning
	now := testutil.NowUTC()
	obs.EndedAt = &now
	obs.Output = map[string]any{"result": "success"}

	err = repo.Update(ctx, obs)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, obs.ID)
	require.NoError(t, err)
	assert.Equal(t, "updated-name", found.Name)
	assert.Equal(t, domain.ObservationLevelWarning, found.Level)
	require.NotNil(t, found.EndedAt)
	assert.Equal(t, "success", found.Output["result"])
}

func TestObservationRepository_Delete(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	obs := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "to-delete",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	err = repo.Delete(ctx, obs.ID)
	require.NoError(t, err)

	_, err = repo.GetByID(ctx, obs.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestObservationRepository_List_NoFilter(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create multiple observations
	for i := 0; i < 3; i++ {
		obs := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "span-" + string(rune('a'+i)),
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, obs)
		require.NoError(t, err)
	}

	observations, err := repo.List(ctx, repository.ObservationFilter{})
	require.NoError(t, err)
	assert.Len(t, observations, 3)
}

func TestObservationRepository_List_WithTraceFilter(t *testing.T) {
	db, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create another trace
	otherTraceID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create observations
	obs1 := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "span-1",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	obs2 := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   otherTraceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "span-2",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}

	err = repo.Create(ctx, obs1)
	require.NoError(t, err)
	err = repo.Create(ctx, obs2)
	require.NoError(t, err)

	// Filter by trace
	observations, err := repo.List(ctx, repository.ObservationFilter{TraceID: &traceID})
	require.NoError(t, err)
	assert.Len(t, observations, 1)
	assert.Equal(t, "span-1", observations[0].Name)
}

func TestObservationRepository_List_WithTypeFilter(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	model := "gpt-4"
	span := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "span",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	generation := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeGeneration,
		Name:      "generation",
		Model:     &model,
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, span)
	require.NoError(t, err)
	err = repo.Create(ctx, generation)
	require.NoError(t, err)

	// Filter by type
	obsType := domain.ObservationTypeGeneration
	observations, err := repo.List(ctx, repository.ObservationFilter{Type: &obsType})
	require.NoError(t, err)
	assert.Len(t, observations, 1)
	assert.Equal(t, "generation", observations[0].Name)
}

func TestObservationRepository_List_WithPagination(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create 5 observations
	for i := 0; i < 5; i++ {
		obs := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "span-" + string(rune('a'+i)),
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC().Add(time.Duration(i) * time.Minute),
		}
		err := repo.Create(ctx, obs)
		require.NoError(t, err)
	}

	// Get first page
	observations, err := repo.List(ctx, repository.ObservationFilter{Limit: 2, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, observations, 2)

	// Get second page
	observations, err = repo.List(ctx, repository.ObservationFilter{Limit: 2, Offset: 2})
	require.NoError(t, err)
	assert.Len(t, observations, 2)

	// Get last page
	observations, err = repo.List(ctx, repository.ObservationFilter{Limit: 2, Offset: 4})
	require.NoError(t, err)
	assert.Len(t, observations, 1)
}

func TestObservationRepository_BatchCreate(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	observations := []*domain.Observation{
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "batch-1",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "batch-2",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "batch-3",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		},
	}

	err := repo.BatchCreate(ctx, observations)
	require.NoError(t, err)

	// Verify all created
	found, err := repo.GetByTraceID(ctx, traceID)
	require.NoError(t, err)
	assert.Len(t, found, 3)
}

func TestObservationRepository_DeleteByTraceID(t *testing.T) {
	db, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create another trace
	otherTraceID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create observations for both traces
	for i := 0; i < 3; i++ {
		obs := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "span-" + string(rune('a'+i)),
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, obs)
		require.NoError(t, err)
	}

	other := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   otherTraceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "other-span",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, other)
	require.NoError(t, err)

	// Delete all observations for first trace
	err = repo.DeleteByTraceID(ctx, traceID)
	require.NoError(t, err)

	// Verify first trace observations are deleted
	found, err := repo.GetByTraceID(ctx, traceID)
	require.NoError(t, err)
	assert.Len(t, found, 0)

	// Verify other trace observation still exists
	found, err = repo.GetByTraceID(ctx, otherTraceID)
	require.NoError(t, err)
	assert.Len(t, found, 1)
}

func TestObservationRepository_DeleteByTraceID_Empty(t *testing.T) {
	_, repo, _ := setupObservationTestDB(t)
	ctx := context.Background()

	// Deleting observations for a non-existent trace should not error
	err := repo.DeleteByTraceID(ctx, "nonexistent-trace")
	require.NoError(t, err)
}

func TestObservationRepository_CountByProjectID(t *testing.T) {
	db, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	t.Run("returns 0 for empty project", func(t *testing.T) {
		count, err := repo.CountByProjectID(ctx, "test-project")
		require.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})

	t.Run("counts observations across traces", func(t *testing.T) {
		// Create another trace in the same project
		otherTraceID := testutil.NewUUID()
		_, err := db.Exec(`
			INSERT INTO traces (id, project_id, name, status, started_at)
			VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
		`, otherTraceID)
		require.NoError(t, err)

		// Create 2 observations for first trace
		for i := 0; i < 2; i++ {
			obs := &domain.Observation{
				ID:        testutil.NewUUID(),
				TraceID:   traceID,
				Type:      domain.ObservationTypeSpan,
				Name:      "span",
				Level:     domain.ObservationLevelInfo,
				StartedAt: testutil.NowUTC(),
			}
			err := repo.Create(ctx, obs)
			require.NoError(t, err)
		}

		// Create 3 observations for second trace
		for i := 0; i < 3; i++ {
			obs := &domain.Observation{
				ID:        testutil.NewUUID(),
				TraceID:   otherTraceID,
				Type:      domain.ObservationTypeSpan,
				Name:      "span",
				Level:     domain.ObservationLevelInfo,
				StartedAt: testutil.NowUTC(),
			}
			err := repo.Create(ctx, obs)
			require.NoError(t, err)
		}

		count, err := repo.CountByProjectID(ctx, "test-project")
		require.NoError(t, err)
		assert.Equal(t, int64(5), count)
	})

	t.Run("returns 0 for non-existent project", func(t *testing.T) {
		count, err := repo.CountByProjectID(ctx, "non-existent")
		require.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})
}

func TestObservationRepository_SumTokensByProjectID(t *testing.T) {
	db, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	t.Run("returns 0 for project with no observations", func(t *testing.T) {
		tokens, err := repo.SumTokensByProjectID(ctx, "test-project")
		require.NoError(t, err)
		assert.Equal(t, int64(0), tokens)
	})

	t.Run("sums tokens across all observations", func(t *testing.T) {
		// Create another trace
		otherTraceID := testutil.NewUUID()
		_, err := db.Exec(`
			INSERT INTO traces (id, project_id, name, status, started_at)
			VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
		`, otherTraceID)
		require.NoError(t, err)

		// Create observations with token usage
		obs1 := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeGeneration,
			Name:      "llm-call-1",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
			Usage: &domain.UsageMetrics{
				InputTokens:  100,
				OutputTokens: 50,
			},
		}
		err = repo.Create(ctx, obs1)
		require.NoError(t, err)

		obs2 := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   otherTraceID,
			Type:      domain.ObservationTypeGeneration,
			Name:      "llm-call-2",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
			Usage: &domain.UsageMetrics{
				InputTokens:  200,
				OutputTokens: 100,
			},
		}
		err = repo.Create(ctx, obs2)
		require.NoError(t, err)

		// Total: (100 + 50) + (200 + 100) = 450
		tokens, err := repo.SumTokensByProjectID(ctx, "test-project")
		require.NoError(t, err)
		assert.Equal(t, int64(450), tokens)
	})

	t.Run("handles observations with no token data", func(t *testing.T) {
		obsNoTokens := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      "span-no-tokens",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, obsNoTokens)
		require.NoError(t, err)

		// Should still work - null tokens treated as 0
		tokens, err := repo.SumTokensByProjectID(ctx, "test-project")
		require.NoError(t, err)
		assert.GreaterOrEqual(t, tokens, int64(0))
	})

	t.Run("returns 0 for non-existent project", func(t *testing.T) {
		tokens, err := repo.SumTokensByProjectID(ctx, "non-existent")
		require.NoError(t, err)
		assert.Equal(t, int64(0), tokens)
	})
}

func TestObservationRepository_Update_NotFound(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	obs := &domain.Observation{
		ID:        "nonexistent-id",
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "test",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Update(ctx, obs)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestObservationRepository_Update_AllFields(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create observation with minimal fields
	obs := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "original",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	// Update all fields
	model := "gpt-4"
	graphNode := "node-1"
	checkpointID := "cp-1"
	threadID := "thread-1"
	stepNumber := 5
	now := testutil.NowUTC()
	completionStart := testutil.NowUTC()
	totalCost := 0.05

	obs.Name = "updated"
	obs.Level = domain.ObservationLevelWarning
	obs.Type = domain.ObservationTypeGeneration
	obs.Model = &model
	obs.ModelParameters = map[string]any{"temperature": 0.9}
	obs.Input = map[string]any{"prompt": "hello"}
	obs.Output = map[string]any{"response": "world"}
	obs.Metadata = map[string]any{"key": "value"}
	obs.EndedAt = &now
	obs.CompletionStartTime = &completionStart
	obs.GraphNode = &graphNode
	obs.GraphState = map[string]any{"state": "running"}
	obs.CheckpointID = &checkpointID
	obs.ThreadID = &threadID
	obs.StepNumber = &stepNumber
	obs.Usage = &domain.UsageMetrics{
		InputTokens:  100,
		OutputTokens: 50,
		TotalCost:    &totalCost,
	}

	err = repo.Update(ctx, obs)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, obs.ID)
	require.NoError(t, err)
	assert.Equal(t, "updated", found.Name)
	assert.Equal(t, domain.ObservationLevelWarning, found.Level)
	assert.Equal(t, domain.ObservationTypeGeneration, found.Type)
	require.NotNil(t, found.Model)
	assert.Equal(t, "gpt-4", *found.Model)
	assert.Equal(t, "hello", found.Input["prompt"])
	assert.Equal(t, "world", found.Output["response"])
	assert.Equal(t, "value", found.Metadata["key"])
	assert.NotNil(t, found.EndedAt)
	assert.NotNil(t, found.CompletionStartTime)
	require.NotNil(t, found.GraphNode)
	assert.Equal(t, "node-1", *found.GraphNode)
	require.NotNil(t, found.Usage)
	assert.Equal(t, 100, found.Usage.InputTokens)
	assert.Equal(t, 50, found.Usage.OutputTokens)
	require.NotNil(t, found.Usage.TotalCost)
	assert.Equal(t, 0.05, *found.Usage.TotalCost)
}

func TestObservationRepository_Delete_NotFound(t *testing.T) {
	_, repo, _ := setupObservationTestDB(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestObservationRepository_BatchCreate_Empty(t *testing.T) {
	_, repo, _ := setupObservationTestDB(t)
	ctx := context.Background()

	// Empty batch should succeed without error
	err := repo.BatchCreate(ctx, []*domain.Observation{})
	require.NoError(t, err)
}

func TestObservationRepository_BatchCreate_WithUsage(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	model := "gpt-4"
	totalCost := 0.03
	observations := []*domain.Observation{
		{
			ID:              testutil.NewUUID(),
			TraceID:         traceID,
			Type:            domain.ObservationTypeGeneration,
			Name:            "gen-1",
			Level:           domain.ObservationLevelInfo,
			StartedAt:       testutil.NowUTC(),
			Model:           &model,
			ModelParameters: map[string]any{"temperature": 0.7},
			Usage: &domain.UsageMetrics{
				InputTokens:  50,
				OutputTokens: 25,
				TotalCost:    &totalCost,
			},
		},
		{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeGeneration,
			Name:      "gen-2",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
			Model:     &model,
			Usage: &domain.UsageMetrics{
				InputTokens:  75,
				OutputTokens: 30,
			},
		},
	}

	err := repo.BatchCreate(ctx, observations)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByTraceID(ctx, traceID)
	require.NoError(t, err)
	assert.Len(t, found, 2)
}

func TestObservationRepository_List_WithParentFilter(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create parent observation
	parent := &domain.Observation{
		ID:        testutil.NewUUID(),
		TraceID:   traceID,
		Type:      domain.ObservationTypeSpan,
		Name:      "parent",
		Level:     domain.ObservationLevelInfo,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, parent)
	require.NoError(t, err)

	// Create children
	for i := 0; i < 3; i++ {
		child := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			ParentID:  &parent.ID,
			Type:      domain.ObservationTypeSpan,
			Name:      "child",
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, child)
		require.NoError(t, err)
	}

	// Filter by parent
	observations, err := repo.List(ctx, repository.ObservationFilter{ParentID: &parent.ID})
	require.NoError(t, err)
	assert.Len(t, observations, 3)
}

func TestObservationRepository_List_WithNameFilter(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	// Create observations with different names
	names := []string{"process-input", "llm-call", "process-output"}
	for _, name := range names {
		obs := &domain.Observation{
			ID:        testutil.NewUUID(),
			TraceID:   traceID,
			Type:      domain.ObservationTypeSpan,
			Name:      name,
			Level:     domain.ObservationLevelInfo,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, obs)
		require.NoError(t, err)
	}

	// Filter by name (partial match)
	searchName := "process"
	observations, err := repo.List(ctx, repository.ObservationFilter{Name: &searchName})
	require.NoError(t, err)
	assert.Len(t, observations, 2)
}

func TestObservationRepository_Create_WithCompletionStartTime(t *testing.T) {
	_, repo, traceID := setupObservationTestDB(t)
	ctx := context.Background()

	model := "gpt-4"
	startTime := testutil.NowUTC()
	completionStart := startTime.Add(100 * time.Millisecond)

	obs := &domain.Observation{
		ID:                  testutil.NewUUID(),
		TraceID:             traceID,
		Type:                domain.ObservationTypeGeneration,
		Name:                "streaming-gen",
		Level:               domain.ObservationLevelInfo,
		Model:               &model,
		StartedAt:           startTime,
		CompletionStartTime: &completionStart,
	}

	err := repo.Create(ctx, obs)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, obs.ID)
	require.NoError(t, err)
	require.NotNil(t, found.CompletionStartTime)
}
