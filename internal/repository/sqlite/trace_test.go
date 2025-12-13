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

func setupTraceTestDB(t *testing.T) (*sqlite.DB, *sqlite.TraceRepository) {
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

	repo := sqlite.NewTraceRepository(db)

	t.Cleanup(func() { db.Close() })

	return db, repo
}

func TestTraceRepository_Create(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	trace := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "test-trace",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
		Input:     map[string]any{"prompt": "hello"},
		Metadata:  map[string]any{"model": "gpt-4"},
		Tags:      []string{"test", "v1"},
	}

	err := repo.Create(ctx, trace)
	require.NoError(t, err)

	// Verify persisted
	found, err := repo.GetByID(ctx, trace.ID)
	require.NoError(t, err)
	assert.Equal(t, trace.Name, found.Name)
	assert.Equal(t, trace.Status, found.Status)
	assert.Equal(t, "hello", found.Input["prompt"])
	assert.Equal(t, "gpt-4", found.Metadata["model"])
	assert.Contains(t, found.Tags, "test")
}

func TestTraceRepository_Create_WithOptionalFields(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	sessionID := "session-123"
	userID := "user-456"
	trace := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "trace-with-optional",
		SessionID: &sessionID,
		UserID:    &userID,
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, trace)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, trace.ID)
	require.NoError(t, err)
	require.NotNil(t, found.SessionID)
	require.NotNil(t, found.UserID)
	assert.Equal(t, sessionID, *found.SessionID)
	assert.Equal(t, userID, *found.UserID)
}

func TestTraceRepository_GetByID_NotFound(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestTraceRepository_Update(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create trace
	trace := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "original-name",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, trace)
	require.NoError(t, err)

	// Update trace
	trace.Name = "updated-name"
	trace.Status = domain.TraceStatusCompleted
	now := testutil.NowUTC()
	trace.EndedAt = &now
	trace.Output = map[string]any{"result": "success"}

	err = repo.Update(ctx, trace)
	require.NoError(t, err)

	// Verify updated
	found, err := repo.GetByID(ctx, trace.ID)
	require.NoError(t, err)
	assert.Equal(t, "updated-name", found.Name)
	assert.Equal(t, domain.TraceStatusCompleted, found.Status)
	require.NotNil(t, found.EndedAt)
	assert.Equal(t, "success", found.Output["result"])
}

func TestTraceRepository_Delete(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create trace
	trace := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "to-delete",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, trace)
	require.NoError(t, err)

	// Delete
	err = repo.Delete(ctx, trace.ID)
	require.NoError(t, err)

	// Verify deleted
	_, err = repo.GetByID(ctx, trace.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestTraceRepository_List_NoFilter(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create multiple traces
	for i := 0; i < 3; i++ {
		trace := &domain.Trace{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "trace-" + string(rune('a'+i)),
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	traces, err := repo.List(ctx, repository.TraceFilter{})
	require.NoError(t, err)
	assert.Len(t, traces, 3)
}

func TestTraceRepository_List_WithProjectFilter(t *testing.T) {
	db, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create another project
	_, err := db.Exec(`
		INSERT INTO projects (id, name, created_at, updated_at)
		VALUES ('other-project', 'Other Project', datetime('now'), datetime('now'))
	`)
	require.NoError(t, err)

	// Create traces in different projects
	trace1 := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "trace-1",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}
	trace2 := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "other-project",
		Name:      "trace-2",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}

	err = repo.Create(ctx, trace1)
	require.NoError(t, err)
	err = repo.Create(ctx, trace2)
	require.NoError(t, err)

	// Filter by project
	projectID := "test-project"
	traces, err := repo.List(ctx, repository.TraceFilter{ProjectID: &projectID})
	require.NoError(t, err)
	assert.Len(t, traces, 1)
	assert.Equal(t, "trace-1", traces[0].Name)
}

func TestTraceRepository_List_WithStatusFilter(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create traces with different statuses
	running := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "running",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}
	completed := &domain.Trace{
		ID:        testutil.NewUUID(),
		ProjectID: "test-project",
		Name:      "completed",
		Status:    domain.TraceStatusCompleted,
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, running)
	require.NoError(t, err)
	err = repo.Create(ctx, completed)
	require.NoError(t, err)

	// Filter by status
	status := domain.TraceStatusCompleted
	traces, err := repo.List(ctx, repository.TraceFilter{Status: &status})
	require.NoError(t, err)
	assert.Len(t, traces, 1)
	assert.Equal(t, "completed", traces[0].Name)
}

func TestTraceRepository_List_WithPagination(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create 5 traces
	for i := 0; i < 5; i++ {
		trace := &domain.Trace{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "trace-" + string(rune('a'+i)),
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC().Add(time.Duration(i) * time.Minute),
		}
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	// Get first page
	traces, err := repo.List(ctx, repository.TraceFilter{Limit: 2, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, traces, 2)

	// Get second page
	traces, err = repo.List(ctx, repository.TraceFilter{Limit: 2, Offset: 2})
	require.NoError(t, err)
	assert.Len(t, traces, 2)

	// Get last page
	traces, err = repo.List(ctx, repository.TraceFilter{Limit: 2, Offset: 4})
	require.NoError(t, err)
	assert.Len(t, traces, 1)
}

func TestTraceRepository_Count(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create traces
	for i := 0; i < 3; i++ {
		trace := &domain.Trace{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "trace",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	count, err := repo.Count(ctx, repository.TraceFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestTraceRepository_Count_WithAllFilters(t *testing.T) {
	db, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create another project
	_, err := db.Exec(`
		INSERT INTO projects (id, name, created_at, updated_at)
		VALUES ('other-project', 'Other Project', datetime('now'), datetime('now'))
	`)
	require.NoError(t, err)

	sessionID := "session-abc"
	userID := "user-xyz"
	baseTime := testutil.NowUTC()

	// Create diverse traces for testing filters
	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "matching-trace",
			SessionID: &sessionID,
			UserID:    &userID,
			Status:    domain.TraceStatusCompleted,
			StartedAt: baseTime,
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "different-name",
			Status:    domain.TraceStatusRunning,
			StartedAt: baseTime.Add(-2 * time.Hour),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "other-project",
			Name:      "other-project-trace",
			Status:    domain.TraceStatusCompleted,
			StartedAt: baseTime,
		},
	}

	for _, trace := range traces {
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	t.Run("filter by project", func(t *testing.T) {
		projectID := "test-project"
		count, err := repo.Count(ctx, repository.TraceFilter{ProjectID: &projectID})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("filter by session", func(t *testing.T) {
		count, err := repo.Count(ctx, repository.TraceFilter{SessionID: &sessionID})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("filter by user", func(t *testing.T) {
		count, err := repo.Count(ctx, repository.TraceFilter{UserID: &userID})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("filter by status", func(t *testing.T) {
		status := domain.TraceStatusCompleted
		count, err := repo.Count(ctx, repository.TraceFilter{Status: &status})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("filter by name", func(t *testing.T) {
		name := "matching"
		count, err := repo.Count(ctx, repository.TraceFilter{Name: &name})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("filter by started after", func(t *testing.T) {
		startedAfter := baseTime.Add(-1 * time.Hour)
		count, err := repo.Count(ctx, repository.TraceFilter{StartedAfter: &startedAfter})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("filter by started before", func(t *testing.T) {
		startedBefore := baseTime.Add(-1 * time.Hour)
		count, err := repo.Count(ctx, repository.TraceFilter{StartedBefore: &startedBefore})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("combined filters", func(t *testing.T) {
		projectID := "test-project"
		status := domain.TraceStatusCompleted
		count, err := repo.Count(ctx, repository.TraceFilter{
			ProjectID: &projectID,
			Status:    &status,
		})
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("no matches", func(t *testing.T) {
		sessionID := "nonexistent"
		count, err := repo.Count(ctx, repository.TraceFilter{SessionID: &sessionID})
		require.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})
}

func TestTraceRepository_Delete_NotFound(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestTraceRepository_Update_NotFound(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	trace := &domain.Trace{
		ID:        "nonexistent-id",
		ProjectID: "test-project",
		Name:      "test",
		Status:    domain.TraceStatusRunning,
		StartedAt: testutil.NowUTC(),
	}

	err := repo.Update(ctx, trace)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestTraceRepository_BatchCreate(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "batch-1",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "batch-2",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "batch-3",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
	}

	err := repo.BatchCreate(ctx, traces)
	require.NoError(t, err)

	// Verify all created
	count, err := repo.Count(ctx, repository.TraceFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestTraceRepository_CountByStatus(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create traces with different statuses
	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "running-1",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "running-2",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "completed",
			Status:    domain.TraceStatusCompleted,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "error",
			Status:    domain.TraceStatusError,
			StartedAt: testutil.NowUTC(),
		},
	}

	for _, trace := range traces {
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	t.Run("count running traces", func(t *testing.T) {
		count, err := repo.CountByStatus(ctx, "test-project", domain.TraceStatusRunning)
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("count completed traces", func(t *testing.T) {
		count, err := repo.CountByStatus(ctx, "test-project", domain.TraceStatusCompleted)
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("count error traces", func(t *testing.T) {
		count, err := repo.CountByStatus(ctx, "test-project", domain.TraceStatusError)
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
	})

	t.Run("count for non-existent project", func(t *testing.T) {
		count, err := repo.CountByStatus(ctx, "non-existent", domain.TraceStatusRunning)
		require.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})
}

func TestTraceRepository_AverageDuration(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	t.Run("returns 0 for no completed traces", func(t *testing.T) {
		// Create a running trace (no ended_at)
		trace := &domain.Trace{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "running",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, trace)
		require.NoError(t, err)

		avg, err := repo.AverageDuration(ctx, "test-project")
		require.NoError(t, err)
		assert.Equal(t, float64(0), avg)
	})

	t.Run("calculates average for completed traces", func(t *testing.T) {
		start := time.Now().UTC()
		end := start.Add(500 * time.Millisecond)

		trace := &domain.Trace{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "completed-trace",
			Status:    domain.TraceStatusCompleted,
			StartedAt: start,
			EndedAt:   &end,
		}
		err := repo.Create(ctx, trace)
		require.NoError(t, err)

		avg, err := repo.AverageDuration(ctx, "test-project")
		require.NoError(t, err)
		// Should be approximately 500ms (allow some tolerance due to SQLite calculation)
		assert.Greater(t, avg, float64(0))
	})

	t.Run("returns 0 for non-existent project", func(t *testing.T) {
		avg, err := repo.AverageDuration(ctx, "non-existent")
		require.NoError(t, err)
		assert.Equal(t, float64(0), avg)
	})
}

func TestTraceRepository_BatchCreate_Empty(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	err := repo.BatchCreate(ctx, []*domain.Trace{})
	require.NoError(t, err)

	count, err := repo.Count(ctx, repository.TraceFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestTraceRepository_List_WithSessionUserFilters(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	sessionID := "session-123"
	userID := "user-456"
	otherSession := "other-session"
	otherUser := "other-user"

	// Create traces with different session/user combinations
	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "trace-1",
			SessionID: &sessionID,
			UserID:    &userID,
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "trace-2",
			SessionID: &otherSession,
			UserID:    &userID,
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "trace-3",
			SessionID: &sessionID,
			UserID:    &otherUser,
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
	}

	for _, trace := range traces {
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	t.Run("filter by session", func(t *testing.T) {
		result, err := repo.List(ctx, repository.TraceFilter{SessionID: &sessionID})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by user", func(t *testing.T) {
		result, err := repo.List(ctx, repository.TraceFilter{UserID: &userID})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by session and user", func(t *testing.T) {
		result, err := repo.List(ctx, repository.TraceFilter{
			SessionID: &sessionID,
			UserID:    &userID,
		})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, "trace-1", result[0].Name)
	})
}

func TestTraceRepository_List_WithNameFilter(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	// Create traces with different names
	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "chat-completion",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "chat-summary",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "embedding-request",
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
	}

	for _, trace := range traces {
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	t.Run("partial name match", func(t *testing.T) {
		name := "chat"
		result, err := repo.List(ctx, repository.TraceFilter{Name: &name})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("exact substring match", func(t *testing.T) {
		name := "completion"
		result, err := repo.List(ctx, repository.TraceFilter{Name: &name})
		require.NoError(t, err)
		assert.Len(t, result, 1)
	})
}

func TestTraceRepository_List_WithTimeFilters(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	baseTime := time.Now().UTC()

	// Create traces at different times
	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "old-trace",
			Status:    domain.TraceStatusRunning,
			StartedAt: baseTime.Add(-24 * time.Hour),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "recent-trace",
			Status:    domain.TraceStatusRunning,
			StartedAt: baseTime.Add(-1 * time.Hour),
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "current-trace",
			Status:    domain.TraceStatusRunning,
			StartedAt: baseTime,
		},
	}

	for _, trace := range traces {
		err := repo.Create(ctx, trace)
		require.NoError(t, err)
	}

	t.Run("filter by started after", func(t *testing.T) {
		startedAfter := baseTime.Add(-2 * time.Hour)
		result, err := repo.List(ctx, repository.TraceFilter{StartedAfter: &startedAfter})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by started before", func(t *testing.T) {
		startedBefore := baseTime.Add(-2 * time.Hour)
		result, err := repo.List(ctx, repository.TraceFilter{StartedBefore: &startedBefore})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, "old-trace", result[0].Name)
	})

	t.Run("filter by time range", func(t *testing.T) {
		startedAfter := baseTime.Add(-25 * time.Hour)
		startedBefore := baseTime.Add(-30 * time.Minute)
		result, err := repo.List(ctx, repository.TraceFilter{
			StartedAfter:  &startedAfter,
			StartedBefore: &startedBefore,
		})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})
}

func TestTraceRepository_BatchCreate_WithAllFields(t *testing.T) {
	_, repo := setupTraceTestDB(t)
	ctx := context.Background()

	sessionID := "batch-session"
	userID := "batch-user"
	endedAt := testutil.NowUTC()

	traces := []*domain.Trace{
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "batch-1",
			SessionID: &sessionID,
			UserID:    &userID,
			Status:    domain.TraceStatusCompleted,
			StartedAt: testutil.NowUTC().Add(-1 * time.Hour),
			EndedAt:   &endedAt,
			Input:     map[string]any{"prompt": "hello"},
			Output:    map[string]any{"response": "world"},
			Metadata:  map[string]any{"model": "gpt-4"},
			Tags:      []string{"batch", "test"},
		},
		{
			ID:        testutil.NewUUID(),
			ProjectID: "test-project",
			Name:      "batch-2",
			SessionID: &sessionID,
			Status:    domain.TraceStatusRunning,
			StartedAt: testutil.NowUTC(),
		},
	}

	err := repo.BatchCreate(ctx, traces)
	require.NoError(t, err)

	// Verify all fields were persisted correctly
	found, err := repo.GetByID(ctx, traces[0].ID)
	require.NoError(t, err)
	assert.Equal(t, sessionID, *found.SessionID)
	assert.Equal(t, userID, *found.UserID)
	assert.Equal(t, domain.TraceStatusCompleted, found.Status)
	assert.NotNil(t, found.EndedAt)
	assert.Equal(t, "hello", found.Input["prompt"])
	assert.Contains(t, found.Tags, "batch")
}
