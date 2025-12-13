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

func TestProjectService_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateProjectInput{
		Name:        "My Project",
		Description: ptrString("A test project"),
		Settings:    map[string]any{"theme": "dark"},
	}

	mockProjectRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, project *domain.Project) error {
			assert.NotEmpty(t, project.ID)
			assert.Equal(t, input.Name, project.Name)
			assert.Equal(t, input.Description, project.Description)
			assert.Equal(t, input.Settings, project.Settings)
			assert.False(t, project.CreatedAt.IsZero())
			assert.False(t, project.UpdatedAt.IsZero())
			return nil
		})

	project, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.NotNil(t, project)
	assert.NotEmpty(t, project.ID)
	assert.Equal(t, input.Name, project.Name)
}

func TestProjectService_Create_ValidationError_MissingName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateProjectInput{
		Description: ptrString("No name"),
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrNameRequired)
}

func TestProjectService_Create_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateProjectInput{
		Name: "My Project",
	}

	repoErr := errors.New("database error")
	mockProjectRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(repoErr)

	_, err := svc.Create(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestProjectService_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	expected := &domain.Project{
		ID:        "project-123",
		Name:      "Test Project",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "project-123").
		Return(expected, nil)

	project, err := svc.GetByID(context.Background(), "project-123")

	require.NoError(t, err)
	assert.Equal(t, expected.ID, project.ID)
	assert.Equal(t, expected.Name, project.Name)
}

func TestProjectService_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByID(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProjectService_GetByAPIKey_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	expected := &domain.Project{
		ID:   "project-123",
		Name: "Test Project",
		APIKeys: []domain.APIKey{
			{ID: "key-1", PublicKey: "pk_test_123"},
		},
	}

	mockProjectRepo.EXPECT().
		GetByAPIKey(gomock.Any(), "pk_test_123").
		Return(expected, nil)

	project, err := svc.GetByAPIKey(context.Background(), "pk_test_123")

	require.NoError(t, err)
	assert.Equal(t, expected.ID, project.ID)
}

func TestProjectService_GetByAPIKey_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		GetByAPIKey(gomock.Any(), "invalid_key").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByAPIKey(context.Background(), "invalid_key")

	assert.ErrorIs(t, err, service.ErrAPIKeyNotFound)
}

func TestProjectService_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	existing := &domain.Project{
		ID:        "project-123",
		Name:      "Original Name",
		CreatedAt: time.Now().Add(-time.Hour).UTC(),
		UpdatedAt: time.Now().Add(-time.Hour).UTC(),
	}

	newName := "Updated Name"
	newDesc := "Updated description"
	input := service.UpdateProjectInput{
		Name:        &newName,
		Description: &newDesc,
		Settings:    map[string]any{"updated": true},
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "project-123").
		Return(existing, nil)

	mockProjectRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, project *domain.Project) error {
			assert.Equal(t, newName, project.Name)
			assert.Equal(t, &newDesc, project.Description)
			assert.Equal(t, map[string]any{"updated": true}, project.Settings)
			// UpdatedAt should be recent (not the old value from an hour ago)
			assert.True(t, !project.UpdatedAt.Before(existing.UpdatedAt))
			return nil
		})

	project, err := svc.Update(context.Background(), "project-123", input)

	require.NoError(t, err)
	assert.Equal(t, newName, project.Name)
}

func TestProjectService_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.UpdateProjectInput{
		Name: ptrString("New Name"),
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Update(context.Background(), "nonexistent", input)

	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProjectService_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		Delete(gomock.Any(), "project-123").
		Return(nil)

	err := svc.Delete(context.Background(), "project-123")

	assert.NoError(t, err)
}

func TestProjectService_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		Delete(gomock.Any(), "nonexistent").
		Return(repository.ErrNotFound)

	err := svc.Delete(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProjectService_CreateAPIKey_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateAPIKeyInput{
		Name:    "Production Key",
		KeyType: domain.APIKeyTypePublic,
	}

	// Verify project exists
	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "project-123").
		Return(&domain.Project{ID: "project-123", Name: "Test"}, nil)

	// Add API key
	mockProjectRepo.EXPECT().
		AddAPIKey(gomock.Any(), "project-123", gomock.Any()).
		DoAndReturn(func(ctx context.Context, projectID string, key *domain.APIKey) error {
			assert.NotEmpty(t, key.ID)
			assert.Equal(t, input.Name, key.Name)
			assert.Equal(t, domain.APIKeyTypePublic, key.KeyType)
			assert.True(t, len(key.PublicKey) > 0)
			assert.True(t, key.PublicKey[:3] == "pk_")
			return nil
		})

	key, err := svc.CreateAPIKey(context.Background(), "project-123", input)

	require.NoError(t, err)
	assert.NotEmpty(t, key.ID)
	assert.Equal(t, input.Name, key.Name)
	assert.True(t, key.PublicKey[:3] == "pk_")
}

func TestProjectService_CreateAPIKey_SecretKey(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateAPIKeyInput{
		Name:    "Secret Key",
		KeyType: domain.APIKeyTypeSecret,
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "project-123").
		Return(&domain.Project{ID: "project-123"}, nil)

	mockProjectRepo.EXPECT().
		AddAPIKey(gomock.Any(), "project-123", gomock.Any()).
		DoAndReturn(func(ctx context.Context, projectID string, key *domain.APIKey) error {
			assert.Equal(t, domain.APIKeyTypeSecret, key.KeyType)
			assert.True(t, key.PublicKey[:3] == "sk_")
			return nil
		})

	key, err := svc.CreateAPIKey(context.Background(), "project-123", input)

	require.NoError(t, err)
	assert.True(t, key.PublicKey[:3] == "sk_")
}

func TestProjectService_CreateAPIKey_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateAPIKeyInput{
		KeyType: domain.APIKeyTypePublic,
		// Missing name
	}

	_, err := svc.CreateAPIKey(context.Background(), "project-123", input)

	assert.ErrorIs(t, err, service.ErrNameRequired)
}

func TestProjectService_CreateAPIKey_ProjectNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	input := service.CreateAPIKeyInput{
		Name:    "My Key",
		KeyType: domain.APIKeyTypePublic,
	}

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.CreateAPIKey(context.Background(), "nonexistent", input)

	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProjectService_RevokeAPIKey_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		RevokeAPIKey(gomock.Any(), "project-123", "key-456").
		Return(nil)

	err := svc.RevokeAPIKey(context.Background(), "project-123", "key-456")

	assert.NoError(t, err)
}

func TestProjectService_RevokeAPIKey_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		RevokeAPIKey(gomock.Any(), "project-123", "nonexistent").
		Return(repository.ErrNotFound)

	err := svc.RevokeAPIKey(context.Background(), "project-123", "nonexistent")

	assert.ErrorIs(t, err, service.ErrAPIKeyNotFound)
}

func TestProjectService_GetStats_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObservationRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, mockTraceRepo, mockObservationRepo)

	projectID := "project-123"

	// Project exists
	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), projectID).
		Return(&domain.Project{ID: projectID, Name: "Test"}, nil)

	// Trace count
	mockTraceRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(100), nil)

	// Error count
	mockTraceRepo.EXPECT().
		CountByStatus(gomock.Any(), projectID, domain.TraceStatusError).
		Return(int64(5), nil)

	// Average duration
	mockTraceRepo.EXPECT().
		AverageDuration(gomock.Any(), projectID).
		Return(float64(150.5), nil)

	// Observation count
	mockObservationRepo.EXPECT().
		CountByProjectID(gomock.Any(), projectID).
		Return(int64(500), nil)

	// Tokens used
	mockObservationRepo.EXPECT().
		SumTokensByProjectID(gomock.Any(), projectID).
		Return(int64(10000), nil)

	stats, err := svc.GetStats(context.Background(), projectID)

	require.NoError(t, err)
	assert.Equal(t, int64(100), stats.TraceCount)
	assert.Equal(t, int64(500), stats.ObservationCount)
	assert.Equal(t, int64(5), stats.ErrorCount)
	assert.InDelta(t, 5.0, stats.ErrorRate, 0.01) // 5/100 * 100 = 5%
	assert.Equal(t, float64(150.5), stats.AvgDurationMs)
	assert.Equal(t, int64(10000), stats.TokensUsed)
}

func TestProjectService_GetStats_ProjectNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetStats(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrProjectNotFound)
}

func TestProjectService_GetStats_EmptyProject(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObservationRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, mockTraceRepo, mockObservationRepo)

	projectID := "empty-project"

	// Project exists
	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), projectID).
		Return(&domain.Project{ID: projectID, Name: "Empty"}, nil)

	// All counts return 0
	mockTraceRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(0), nil)

	mockTraceRepo.EXPECT().
		CountByStatus(gomock.Any(), projectID, domain.TraceStatusError).
		Return(int64(0), nil)

	mockTraceRepo.EXPECT().
		AverageDuration(gomock.Any(), projectID).
		Return(float64(0), nil)

	mockObservationRepo.EXPECT().
		CountByProjectID(gomock.Any(), projectID).
		Return(int64(0), nil)

	mockObservationRepo.EXPECT().
		SumTokensByProjectID(gomock.Any(), projectID).
		Return(int64(0), nil)

	stats, err := svc.GetStats(context.Background(), projectID)

	require.NoError(t, err)
	assert.Equal(t, int64(0), stats.TraceCount)
	assert.Equal(t, int64(0), stats.ObservationCount)
	assert.Equal(t, int64(0), stats.ErrorCount)
	assert.Equal(t, float64(0), stats.ErrorRate) // No traces means 0% error rate
	assert.Equal(t, float64(0), stats.AvgDurationMs)
	assert.Equal(t, int64(0), stats.TokensUsed)
}

func TestProjectService_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	projects := []*domain.Project{
		{ID: "p1", Name: "Project 1"},
		{ID: "p2", Name: "Project 2"},
	}

	mockProjectRepo.EXPECT().
		List(gomock.Any(), repository.ProjectFilter{Limit: 20}).
		Return(projects, nil)

	mockProjectRepo.EXPECT().
		Count(gomock.Any(), repository.ProjectFilter{}).
		Return(int64(2), nil)

	result, err := svc.List(context.Background(), service.ProjectListInput{})

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(2), result.TotalCount)
	assert.Equal(t, 20, result.Limit) // Default limit
	assert.Equal(t, 0, result.Offset)
}

func TestProjectService_List_WithPagination(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	projects := []*domain.Project{
		{ID: "p3", Name: "Project 3"},
	}

	mockProjectRepo.EXPECT().
		List(gomock.Any(), repository.ProjectFilter{Limit: 10, Offset: 20}).
		Return(projects, nil)

	mockProjectRepo.EXPECT().
		Count(gomock.Any(), repository.ProjectFilter{}).
		Return(int64(25), nil)

	result, err := svc.List(context.Background(), service.ProjectListInput{Limit: 10, Offset: 20})

	require.NoError(t, err)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, int64(25), result.TotalCount)
	assert.Equal(t, 10, result.Limit)
	assert.Equal(t, 20, result.Offset)
}

func TestProjectService_List_WithNameFilter(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	name := "test"
	projects := []*domain.Project{
		{ID: "p1", Name: "Test Project"},
	}

	mockProjectRepo.EXPECT().
		List(gomock.Any(), repository.ProjectFilter{Name: &name, Limit: 20}).
		Return(projects, nil)

	mockProjectRepo.EXPECT().
		Count(gomock.Any(), repository.ProjectFilter{Name: &name}).
		Return(int64(1), nil)

	result, err := svc.List(context.Background(), service.ProjectListInput{Name: &name})

	require.NoError(t, err)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, int64(1), result.TotalCount)
}

func TestProjectService_List_Empty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]*domain.Project{}, nil)

	mockProjectRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(0), nil)

	result, err := svc.List(context.Background(), service.ProjectListInput{})

	require.NoError(t, err)
	assert.Len(t, result.Items, 0)
	assert.Equal(t, int64(0), result.TotalCount)
}

func TestProjectService_List_DefaultLimit(t *testing.T) {
	tests := []struct {
		name          string
		inputLimit    int
		expectedLimit int
	}{
		{"zero limit uses default", 0, 20},
		{"negative limit uses default", -5, 20},
		{"large limit capped at 100", 200, 100},
		{"valid limit preserved", 50, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
			svc := service.NewProjectService(mockProjectRepo, nil, nil)

			mockProjectRepo.EXPECT().
				List(gomock.Any(), repository.ProjectFilter{Limit: tt.expectedLimit}).
				Return([]*domain.Project{}, nil)

			mockProjectRepo.EXPECT().
				Count(gomock.Any(), repository.ProjectFilter{}).
				Return(int64(0), nil)

			result, err := svc.List(context.Background(), service.ProjectListInput{Limit: tt.inputLimit})

			require.NoError(t, err)
			assert.Equal(t, tt.expectedLimit, result.Limit)
		})
	}
}

func TestProjectService_List_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	repoErr := errors.New("database error")
	mockProjectRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(nil, repoErr)

	_, err := svc.List(context.Background(), service.ProjectListInput{})

	assert.Error(t, err)
}

func TestProjectService_List_CountError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)
	svc := service.NewProjectService(mockProjectRepo, nil, nil)

	mockProjectRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]*domain.Project{}, nil)

	mockProjectRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(0), errors.New("count error"))

	_, err := svc.List(context.Background(), service.ProjectListInput{})

	assert.Error(t, err)
}
