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

func setupScoreTestDB(t *testing.T) (*sqlite.DB, *sqlite.ScoreRepository, string, string) {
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

	// Create a test observation
	observationID := testutil.NewUUID()
	_, err = db.Exec(`
		INSERT INTO observations (id, trace_id, type, name, level, started_at)
		VALUES (?, ?, 'SPAN', 'test-observation', 'INFO', datetime('now'))
	`, observationID, traceID)
	require.NoError(t, err)

	repo := sqlite.NewScoreRepository(db)

	t.Cleanup(func() { db.Close() })

	return db, repo, traceID, observationID
}

func TestScoreRepository_Create_Numeric(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "accuracy",
		Value:     0.95,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, score)
	require.NoError(t, err)

	// Verify persisted
	found, err := repo.GetByID(ctx, score.ID)
	require.NoError(t, err)
	assert.Equal(t, score.Name, found.Name)
	assert.Equal(t, domain.ScoreValueTypeNumeric, found.ValueType)
	assert.Equal(t, domain.ScoreSourceAPI, found.Source)

	numVal, ok := found.NumericValue()
	require.True(t, ok)
	assert.InDelta(t, 0.95, numVal, 0.001)
}

func TestScoreRepository_Create_Boolean(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "is_correct",
		Value:     true,
		ValueType: domain.ScoreValueTypeBoolean,
		Source:    domain.ScoreSourceAnnotation,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, score)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, score.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ScoreValueTypeBoolean, found.ValueType)

	boolVal, ok := found.BooleanValue()
	require.True(t, ok)
	assert.True(t, boolVal)
}

func TestScoreRepository_Create_Categorical(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "sentiment",
		Value:     "positive",
		ValueType: domain.ScoreValueTypeCategorical,
		Source:    domain.ScoreSourceEval,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, score)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, score.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ScoreValueTypeCategorical, found.ValueType)

	catVal, ok := found.CategoricalValue()
	require.True(t, ok)
	assert.Equal(t, "positive", catVal)
}

func TestScoreRepository_Create_ForObservation(t *testing.T) {
	_, repo, _, observationID := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:            testutil.NewUUID(),
		ObservationID: &observationID,
		Name:          "latency_score",
		Value:         0.8,
		ValueType:     domain.ScoreValueTypeNumeric,
		Source:        domain.ScoreSourceAPI,
		CreatedAt:     testutil.NowUTC(),
	}

	err := repo.Create(ctx, score)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, score.ID)
	require.NoError(t, err)
	require.NotNil(t, found.ObservationID)
	assert.Equal(t, observationID, *found.ObservationID)
}

func TestScoreRepository_Create_WithComment(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	comment := "Excellent response quality"
	score := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "quality",
		Value:     5.0,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAnnotation,
		Comment:   &comment,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, score)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, score.ID)
	require.NoError(t, err)
	require.NotNil(t, found.Comment)
	assert.Equal(t, comment, *found.Comment)
}

func TestScoreRepository_GetByID_NotFound(t *testing.T) {
	_, repo, _, _ := setupScoreTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestScoreRepository_GetByTraceID(t *testing.T) {
	db, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	// Create another trace
	otherTraceID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create scores for first trace
	for i := 0; i < 3; i++ {
		score := &domain.Score{
			ID:        testutil.NewUUID(),
			TraceID:   &traceID,
			Name:      "score-" + string(rune('a'+i)),
			Value:     float64(i) * 0.1,
			ValueType: domain.ScoreValueTypeNumeric,
			Source:    domain.ScoreSourceAPI,
			CreatedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, score)
		require.NoError(t, err)
	}

	// Create score for other trace
	other := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &otherTraceID,
		Name:      "other-score",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, other)
	require.NoError(t, err)

	// Get scores for first trace
	scores, err := repo.GetByTraceID(ctx, traceID)
	require.NoError(t, err)
	assert.Len(t, scores, 3)
}

func TestScoreRepository_GetByObservationID(t *testing.T) {
	db, repo, traceID, observationID := setupScoreTestDB(t)
	ctx := context.Background()

	// Create another observation
	otherObsID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO observations (id, trace_id, type, name, level, started_at)
		VALUES (?, ?, 'SPAN', 'other-obs', 'INFO', datetime('now'))
	`, otherObsID, traceID)
	require.NoError(t, err)

	// Create scores for first observation
	for i := 0; i < 2; i++ {
		score := &domain.Score{
			ID:            testutil.NewUUID(),
			ObservationID: &observationID,
			Name:          "obs-score-" + string(rune('a'+i)),
			Value:         float64(i) * 0.1,
			ValueType:     domain.ScoreValueTypeNumeric,
			Source:        domain.ScoreSourceAPI,
			CreatedAt:     testutil.NowUTC(),
		}
		err := repo.Create(ctx, score)
		require.NoError(t, err)
	}

	// Create score for other observation
	other := &domain.Score{
		ID:            testutil.NewUUID(),
		ObservationID: &otherObsID,
		Name:          "other-obs-score",
		Value:         0.7,
		ValueType:     domain.ScoreValueTypeNumeric,
		Source:        domain.ScoreSourceAPI,
		CreatedAt:     testutil.NowUTC(),
	}
	err = repo.Create(ctx, other)
	require.NoError(t, err)

	// Get scores for first observation
	scores, err := repo.GetByObservationID(ctx, observationID)
	require.NoError(t, err)
	assert.Len(t, scores, 2)
}

func TestScoreRepository_GetByObservationID_Empty(t *testing.T) {
	_, repo, _, _ := setupScoreTestDB(t)
	ctx := context.Background()

	// Get scores for non-existent observation
	scores, err := repo.GetByObservationID(ctx, "nonexistent-obs")
	require.NoError(t, err)
	assert.Len(t, scores, 0)
}

func TestScoreRepository_List_WithObservationIDFilter(t *testing.T) {
	db, repo, traceID, observationID := setupScoreTestDB(t)
	ctx := context.Background()

	// Create another observation
	otherObsID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO observations (id, trace_id, type, name, level, started_at)
		VALUES (?, ?, 'SPAN', 'other-obs', 'INFO', datetime('now'))
	`, otherObsID, traceID)
	require.NoError(t, err)

	// Create score for first observation
	score1 := &domain.Score{
		ID:            testutil.NewUUID(),
		ObservationID: &observationID,
		Name:          "obs-score",
		Value:         0.9,
		ValueType:     domain.ScoreValueTypeNumeric,
		Source:        domain.ScoreSourceAPI,
		CreatedAt:     testutil.NowUTC(),
	}
	err = repo.Create(ctx, score1)
	require.NoError(t, err)

	// Create score for other observation
	score2 := &domain.Score{
		ID:            testutil.NewUUID(),
		ObservationID: &otherObsID,
		Name:          "other-obs-score",
		Value:         0.7,
		ValueType:     domain.ScoreValueTypeNumeric,
		Source:        domain.ScoreSourceAPI,
		CreatedAt:     testutil.NowUTC(),
	}
	err = repo.Create(ctx, score2)
	require.NoError(t, err)

	// Filter by observation ID
	scores, err := repo.List(ctx, repository.ScoreFilter{ObservationID: &observationID})
	require.NoError(t, err)
	assert.Len(t, scores, 1)
	assert.Equal(t, "obs-score", scores[0].Name)
}

func TestScoreRepository_Update(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "original-score",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, score)
	require.NoError(t, err)

	// Update
	score.Value = 0.9
	comment := "Updated after review"
	score.Comment = &comment

	err = repo.Update(ctx, score)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, score.ID)
	require.NoError(t, err)

	numVal, ok := found.NumericValue()
	require.True(t, ok)
	assert.InDelta(t, 0.9, numVal, 0.001)
	require.NotNil(t, found.Comment)
	assert.Equal(t, comment, *found.Comment)
}

func TestScoreRepository_Delete(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "to-delete",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, score)
	require.NoError(t, err)

	err = repo.Delete(ctx, score.ID)
	require.NoError(t, err)

	_, err = repo.GetByID(ctx, score.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestScoreRepository_List_NoFilter(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	// Create multiple scores
	for i := 0; i < 3; i++ {
		score := &domain.Score{
			ID:        testutil.NewUUID(),
			TraceID:   &traceID,
			Name:      "score-" + string(rune('a'+i)),
			Value:     float64(i) * 0.1,
			ValueType: domain.ScoreValueTypeNumeric,
			Source:    domain.ScoreSourceAPI,
			CreatedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, score)
		require.NoError(t, err)
	}

	scores, err := repo.List(ctx, repository.ScoreFilter{})
	require.NoError(t, err)
	assert.Len(t, scores, 3)
}

func TestScoreRepository_List_WithNameFilter(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score1 := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "accuracy",
		Value:     0.9,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	score2 := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "precision",
		Value:     0.85,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, score1)
	require.NoError(t, err)
	err = repo.Create(ctx, score2)
	require.NoError(t, err)

	// Filter by name
	name := "accuracy"
	scores, err := repo.List(ctx, repository.ScoreFilter{Name: &name})
	require.NoError(t, err)
	assert.Len(t, scores, 1)
	assert.Equal(t, "accuracy", scores[0].Name)
}

func TestScoreRepository_List_WithSourceFilter(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	apiScore := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "api-score",
		Value:     0.9,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	annotationScore := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "annotation-score",
		Value:     0.85,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAnnotation,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, apiScore)
	require.NoError(t, err)
	err = repo.Create(ctx, annotationScore)
	require.NoError(t, err)

	// Filter by source
	source := domain.ScoreSourceAnnotation
	scores, err := repo.List(ctx, repository.ScoreFilter{Source: &source})
	require.NoError(t, err)
	assert.Len(t, scores, 1)
	assert.Equal(t, domain.ScoreSourceAnnotation, scores[0].Source)
}

func TestScoreRepository_List_WithPagination(t *testing.T) {
	_, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	// Create 5 scores
	for i := 0; i < 5; i++ {
		score := &domain.Score{
			ID:        testutil.NewUUID(),
			TraceID:   &traceID,
			Name:      "score-" + string(rune('a'+i)),
			Value:     float64(i) * 0.1,
			ValueType: domain.ScoreValueTypeNumeric,
			Source:    domain.ScoreSourceAPI,
			CreatedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, score)
		require.NoError(t, err)
	}

	// Get first page
	scores, err := repo.List(ctx, repository.ScoreFilter{Limit: 2, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, scores, 2)

	// Get second page
	scores, err = repo.List(ctx, repository.ScoreFilter{Limit: 2, Offset: 2})
	require.NoError(t, err)
	assert.Len(t, scores, 2)

	// Get last page
	scores, err = repo.List(ctx, repository.ScoreFilter{Limit: 2, Offset: 4})
	require.NoError(t, err)
	assert.Len(t, scores, 1)
}

func TestScoreRepository_Update_NotFound(t *testing.T) {
	_, repo, _, _ := setupScoreTestDB(t)
	ctx := context.Background()

	score := &domain.Score{
		ID:        "nonexistent-id",
		Name:      "test",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}

	err := repo.Update(ctx, score)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestScoreRepository_Delete_NotFound(t *testing.T) {
	_, repo, _, _ := setupScoreTestDB(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestScoreRepository_List_WithTraceIDFilter(t *testing.T) {
	db, repo, traceID, _ := setupScoreTestDB(t)
	ctx := context.Background()

	// Create another trace
	otherTraceID := testutil.NewUUID()
	_, err := db.Exec(`
		INSERT INTO traces (id, project_id, name, status, started_at)
		VALUES (?, 'test-project', 'other-trace', 'RUNNING', datetime('now'))
	`, otherTraceID)
	require.NoError(t, err)

	// Create score for first trace
	score1 := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &traceID,
		Name:      "trace1-score",
		Value:     0.9,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, score1)
	require.NoError(t, err)

	// Create score for other trace
	score2 := &domain.Score{
		ID:        testutil.NewUUID(),
		TraceID:   &otherTraceID,
		Name:      "trace2-score",
		Value:     0.7,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, score2)
	require.NoError(t, err)

	// Filter by trace ID
	scores, err := repo.List(ctx, repository.ScoreFilter{TraceID: &traceID})
	require.NoError(t, err)
	assert.Len(t, scores, 1)
	assert.Equal(t, "trace1-score", scores[0].Name)
}
