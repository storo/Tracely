package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/test/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestTraceService_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	input := service.CreateTraceInput{
		Name:      "test-trace",
		ProjectID: "project-123",
		SessionID: ptrString("session-456"),
		UserID:    ptrString("user-789"),
		Input:     map[string]any{"query": "hello"},
		Metadata:  map[string]any{"env": "test"},
		Tags:      []string{"tag1", "tag2"},
	}

	// Expect project exists check
	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "project-123").
		Return(&domain.Project{ID: "project-123", Name: "Test Project"}, nil)

	// Expect trace creation
	mockTraceRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, trace *domain.Trace) error {
			assert.NotEmpty(t, trace.ID)
			assert.Equal(t, input.Name, trace.Name)
			assert.Equal(t, input.ProjectID, trace.ProjectID)
			assert.Equal(t, input.SessionID, trace.SessionID)
			assert.Equal(t, input.UserID, trace.UserID)
			assert.Equal(t, input.Input, trace.Input)
			assert.Equal(t, input.Metadata, trace.Metadata)
			assert.Equal(t, input.Tags, trace.Tags)
			assert.Equal(t, domain.TraceStatusRunning, trace.Status)
			assert.False(t, trace.StartedAt.IsZero())
			return nil
		})

	trace, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.NotNil(t, trace)
	assert.NotEmpty(t, trace.ID)
	assert.Equal(t, input.Name, trace.Name)
	assert.Equal(t, input.ProjectID, trace.ProjectID)
}

func TestTraceService_Create_ValidationError_MissingName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	input := service.CreateTraceInput{
		ProjectID: "project-123",
	}

	// No repository calls expected for validation errors

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrNameRequired)
}

func TestTraceService_Create_ValidationError_MissingProjectID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	input := service.CreateTraceInput{
		Name: "test-trace",
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrProjectIDRequired)
}

func TestTraceService_Create_ProjectNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	input := service.CreateTraceInput{
		Name:      "test-trace",
		ProjectID: "nonexistent-project",
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent-project").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestTraceService_Create_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	input := service.CreateTraceInput{
		Name:      "test-trace",
		ProjectID: "project-123",
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "project-123").
		Return(&domain.Project{ID: "project-123"}, nil)

	repoErr := errors.New("database error")
	mockTraceRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(repoErr)

	_, err := svc.Create(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestTraceService_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	expectedTrace := &domain.Trace{
		ID:        "trace-123",
		Name:      "test-trace",
		ProjectID: "project-123",
		Status:    domain.TraceStatusRunning,
		StartedAt: time.Now().UTC(),
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(expectedTrace, nil)

	trace, err := svc.GetByID(context.Background(), "trace-123")

	require.NoError(t, err)
	assert.Equal(t, expectedTrace.ID, trace.ID)
	assert.Equal(t, expectedTrace.Name, trace.Name)
}

func TestTraceService_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByID(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrTraceNotFound)
}

func TestTraceService_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	projectID := "project-123"
	input := service.TraceListInput{
		ProjectID: &projectID,
		Limit:     10,
		Offset:    0,
	}

	expectedTraces := []*domain.Trace{
		{ID: "trace-1", Name: "trace-1", ProjectID: projectID},
		{ID: "trace-2", Name: "trace-2", ProjectID: projectID},
	}

	mockTraceRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, filter repository.TraceFilter) ([]*domain.Trace, error) {
			assert.Equal(t, &projectID, filter.ProjectID)
			assert.Equal(t, 10, filter.Limit)
			assert.Equal(t, 0, filter.Offset)
			return expectedTraces, nil
		})

	mockTraceRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(2), nil)

	result, err := svc.List(context.Background(), input)

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(2), result.TotalCount)
	assert.Equal(t, 10, result.Limit)
	assert.Equal(t, 0, result.Offset)
}

func TestTraceService_List_WithFilters(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	projectID := "project-123"
	sessionID := "session-456"
	status := domain.TraceStatusCompleted
	startedAfter := time.Now().Add(-24 * time.Hour)

	input := service.TraceListInput{
		ProjectID:    &projectID,
		SessionID:    &sessionID,
		Status:       &status,
		StartedAfter: &startedAfter,
		Tags:         []string{"important"},
		Limit:        20,
		Offset:       10,
	}

	mockTraceRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, filter repository.TraceFilter) ([]*domain.Trace, error) {
			assert.Equal(t, &projectID, filter.ProjectID)
			assert.Equal(t, &sessionID, filter.SessionID)
			assert.Equal(t, &status, filter.Status)
			assert.Equal(t, &startedAfter, filter.StartedAfter)
			assert.Equal(t, []string{"important"}, filter.Tags)
			assert.Equal(t, 20, filter.Limit)
			assert.Equal(t, 10, filter.Offset)
			return []*domain.Trace{}, nil
		})

	mockTraceRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(0), nil)

	result, err := svc.List(context.Background(), input)

	require.NoError(t, err)
	assert.Len(t, result.Items, 0)
}

func TestTraceService_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	existingTrace := &domain.Trace{
		ID:        "trace-123",
		Name:      "original-name",
		ProjectID: "project-123",
		Status:    domain.TraceStatusRunning,
		StartedAt: time.Now().UTC(),
	}

	newName := "updated-name"
	newStatus := domain.TraceStatusCompleted
	now := time.Now().UTC()
	input := service.UpdateTraceInput{
		Name:     &newName,
		Output:   map[string]any{"result": "success"},
		Metadata: map[string]any{"updated": true},
		Tags:     []string{"completed"},
		Status:   &newStatus,
		EndedAt:  &now,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(existingTrace, nil)

	mockTraceRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, trace *domain.Trace) error {
			assert.Equal(t, newName, trace.Name)
			assert.Equal(t, map[string]any{"result": "success"}, trace.Output)
			assert.Equal(t, map[string]any{"updated": true}, trace.Metadata)
			assert.Equal(t, []string{"completed"}, trace.Tags)
			assert.Equal(t, domain.TraceStatusCompleted, trace.Status)
			assert.NotNil(t, trace.EndedAt)
			return nil
		})

	trace, err := svc.Update(context.Background(), "trace-123", input)

	require.NoError(t, err)
	assert.Equal(t, newName, trace.Name)
	assert.Equal(t, domain.TraceStatusCompleted, trace.Status)
}

func TestTraceService_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	input := service.UpdateTraceInput{
		Name: ptrString("new-name"),
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Update(context.Background(), "nonexistent", input)

	assert.ErrorIs(t, err, service.ErrTraceNotFound)
}

func TestTraceService_Update_PartialUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	existingTrace := &domain.Trace{
		ID:        "trace-123",
		Name:      "original-name",
		ProjectID: "project-123",
		Status:    domain.TraceStatusRunning,
		Input:     map[string]any{"query": "original"},
		Metadata:  map[string]any{"env": "prod"},
		Tags:      []string{"original-tag"},
		StartedAt: time.Now().UTC(),
	}

	// Only update output
	input := service.UpdateTraceInput{
		Output: map[string]any{"result": "done"},
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(existingTrace, nil)

	mockTraceRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, trace *domain.Trace) error {
			// Name, metadata, tags should remain unchanged
			assert.Equal(t, "original-name", trace.Name)
			assert.Equal(t, map[string]any{"env": "prod"}, trace.Metadata)
			assert.Equal(t, []string{"original-tag"}, trace.Tags)
			// Only output should be updated
			assert.Equal(t, map[string]any{"result": "done"}, trace.Output)
			return nil
		})

	trace, err := svc.Update(context.Background(), "trace-123", input)

	require.NoError(t, err)
	assert.Equal(t, "original-name", trace.Name)
}

func TestTraceService_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		Delete(gomock.Any(), "trace-123").
		Return(nil)

	err := svc.Delete(context.Background(), "trace-123")

	assert.NoError(t, err)
}

func TestTraceService_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewTraceService(mockTraceRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		Delete(gomock.Any(), "nonexistent").
		Return(repository.ErrNotFound)

	err := svc.Delete(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrTraceNotFound)
}

// Helper functions
func ptrString(s string) *string {
	return &s
}
