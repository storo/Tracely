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

func TestObservationService_Create_Span_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.CreateObservationInput{
		TraceID:  "trace-123",
		Name:     "test-span",
		Type:     domain.ObservationTypeSpan,
		Level:    domain.ObservationLevelInfo,
		Input:    map[string]any{"query": "hello"},
		Metadata: map[string]any{"env": "test"},
	}

	// Expect trace exists check
	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123", Name: "Test Trace"}, nil)

	// Expect observation creation
	mockObsRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, obs *domain.Observation) error {
			assert.NotEmpty(t, obs.ID)
			assert.Equal(t, input.TraceID, obs.TraceID)
			assert.Equal(t, input.Name, obs.Name)
			assert.Equal(t, domain.ObservationTypeSpan, obs.Type)
			assert.Equal(t, domain.ObservationLevelInfo, obs.Level)
			assert.Equal(t, input.Input, obs.Input)
			assert.Equal(t, input.Metadata, obs.Metadata)
			assert.False(t, obs.StartedAt.IsZero())
			return nil
		})

	obs, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.NotNil(t, obs)
	assert.NotEmpty(t, obs.ID)
	assert.Equal(t, input.Name, obs.Name)
}

func TestObservationService_Create_Generation_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	model := "gpt-4"
	input := service.CreateObservationInput{
		TraceID:         "trace-123",
		Name:            "llm-call",
		Type:            domain.ObservationTypeGeneration,
		Model:           &model,
		ModelParameters: map[string]any{"temperature": 0.7},
		Input:           map[string]any{"prompt": "Hello"},
		Usage: &domain.UsageMetrics{
			InputTokens:  10,
			OutputTokens: 20,
		},
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123"}, nil)

	mockObsRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, obs *domain.Observation) error {
			assert.Equal(t, domain.ObservationTypeGeneration, obs.Type)
			assert.Equal(t, &model, obs.Model)
			assert.NotNil(t, obs.Usage)
			assert.Equal(t, 10, obs.Usage.InputTokens)
			assert.Equal(t, 20, obs.Usage.OutputTokens)
			return nil
		})

	obs, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, domain.ObservationTypeGeneration, obs.Type)
}

func TestObservationService_Create_WithParent(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	parentID := "parent-obs-123"
	input := service.CreateObservationInput{
		TraceID:  "trace-123",
		ParentID: &parentID,
		Name:     "child-span",
		Type:     domain.ObservationTypeSpan,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123"}, nil)

	mockObsRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, obs *domain.Observation) error {
			assert.Equal(t, &parentID, obs.ParentID)
			return nil
		})

	obs, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, &parentID, obs.ParentID)
}

func TestObservationService_Create_WithLangGraphFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	graphNode := "agent"
	checkpointID := "cp-123"
	threadID := "thread-456"
	stepNumber := 3

	input := service.CreateObservationInput{
		TraceID:      "trace-123",
		Name:         "graph-node-exec",
		Type:         domain.ObservationTypeSpan,
		GraphNode:    &graphNode,
		GraphState:   map[string]any{"messages": []any{"hello"}},
		CheckpointID: &checkpointID,
		ThreadID:     &threadID,
		StepNumber:   &stepNumber,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123"}, nil)

	mockObsRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, obs *domain.Observation) error {
			assert.Equal(t, &graphNode, obs.GraphNode)
			assert.Equal(t, map[string]any{"messages": []any{"hello"}}, obs.GraphState)
			assert.Equal(t, &checkpointID, obs.CheckpointID)
			assert.Equal(t, &threadID, obs.ThreadID)
			assert.Equal(t, &stepNumber, obs.StepNumber)
			return nil
		})

	obs, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, &graphNode, obs.GraphNode)
}

func TestObservationService_Create_ValidationError_MissingTraceID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.CreateObservationInput{
		Name: "test-span",
		Type: domain.ObservationTypeSpan,
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrTraceIDRequired)
}

func TestObservationService_Create_ValidationError_MissingName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.CreateObservationInput{
		TraceID: "trace-123",
		Type:    domain.ObservationTypeSpan,
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrNameRequired)
}

func TestObservationService_Create_ValidationError_InvalidType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.CreateObservationInput{
		TraceID: "trace-123",
		Name:    "test",
		Type:    domain.ObservationType("INVALID"),
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrInvalidObservationType)
}

func TestObservationService_Create_TraceNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.CreateObservationInput{
		TraceID: "nonexistent",
		Name:    "test-span",
		Type:    domain.ObservationTypeSpan,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrTraceNotFound)
}

func TestObservationService_Create_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.CreateObservationInput{
		TraceID: "trace-123",
		Name:    "test-span",
		Type:    domain.ObservationTypeSpan,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123"}, nil)

	repoErr := errors.New("database error")
	mockObsRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(repoErr)

	_, err := svc.Create(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestObservationService_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	expected := &domain.Observation{
		ID:        "obs-123",
		TraceID:   "trace-123",
		Name:      "test-span",
		Type:      domain.ObservationTypeSpan,
		StartedAt: time.Now().UTC(),
	}

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), "obs-123").
		Return(expected, nil)

	obs, err := svc.GetByID(context.Background(), "obs-123")

	require.NoError(t, err)
	assert.Equal(t, expected.ID, obs.ID)
	assert.Equal(t, expected.Name, obs.Name)
}

func TestObservationService_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByID(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrObservationNotFound)
}

func TestObservationService_GetByTraceID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	expected := []*domain.Observation{
		{ID: "obs-1", TraceID: "trace-123", Name: "span-1"},
		{ID: "obs-2", TraceID: "trace-123", Name: "span-2"},
	}

	mockObsRepo.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return(expected, nil)

	observations, err := svc.GetByTraceID(context.Background(), "trace-123")

	require.NoError(t, err)
	assert.Len(t, observations, 2)
}

func TestObservationService_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	existing := &domain.Observation{
		ID:        "obs-123",
		TraceID:   "trace-123",
		Name:      "original-name",
		Type:      domain.ObservationTypeSpan,
		Level:     domain.ObservationLevelInfo,
		StartedAt: time.Now().UTC(),
	}

	newName := "updated-name"
	newLevel := domain.ObservationLevelWarning
	now := time.Now().UTC()
	input := service.UpdateObservationInput{
		Name:     &newName,
		Level:    &newLevel,
		Output:   map[string]any{"result": "done"},
		Metadata: map[string]any{"updated": true},
		EndedAt:  &now,
	}

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), "obs-123").
		Return(existing, nil)

	mockObsRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, obs *domain.Observation) error {
			assert.Equal(t, newName, obs.Name)
			assert.Equal(t, newLevel, obs.Level)
			assert.Equal(t, map[string]any{"result": "done"}, obs.Output)
			assert.NotNil(t, obs.EndedAt)
			return nil
		})

	obs, err := svc.Update(context.Background(), "obs-123", input)

	require.NoError(t, err)
	assert.Equal(t, newName, obs.Name)
}

func TestObservationService_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	input := service.UpdateObservationInput{
		Name: ptrString("new-name"),
	}

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Update(context.Background(), "nonexistent", input)

	assert.ErrorIs(t, err, service.ErrObservationNotFound)
}

func TestObservationService_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	mockObsRepo.EXPECT().
		Delete(gomock.Any(), "obs-123").
		Return(nil)

	err := svc.Delete(context.Background(), "obs-123")

	assert.NoError(t, err)
}

func TestObservationService_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewObservationService(mockObsRepo, mockTraceRepo)

	mockObsRepo.EXPECT().
		Delete(gomock.Any(), "nonexistent").
		Return(repository.ErrNotFound)

	err := svc.Delete(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrObservationNotFound)
}
