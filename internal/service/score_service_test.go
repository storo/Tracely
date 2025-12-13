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

func TestScoreService_Create_Numeric_ForTrace(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "trace-123"
	input := service.CreateScoreInput{
		TraceID:   &traceID,
		Name:      "accuracy",
		Value:     0.95,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
		Comment:   ptrString("Good accuracy"),
	}

	// Verify trace exists
	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), traceID).
		Return(&domain.Trace{ID: traceID}, nil)

	// Create score
	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, score *domain.Score) error {
			assert.NotEmpty(t, score.ID)
			assert.Equal(t, &traceID, score.TraceID)
			assert.Nil(t, score.ObservationID)
			assert.Equal(t, input.Name, score.Name)
			assert.Equal(t, 0.95, score.Value)
			assert.Equal(t, domain.ScoreValueTypeNumeric, score.ValueType)
			assert.Equal(t, domain.ScoreSourceAPI, score.Source)
			return nil
		})

	score, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.NotEmpty(t, score.ID)
	assert.Equal(t, input.Name, score.Name)
}

func TestScoreService_Create_Boolean_ForObservation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	obsID := "obs-123"
	input := service.CreateScoreInput{
		ObservationID: &obsID,
		Name:          "is_correct",
		Value:         true,
		ValueType:     domain.ScoreValueTypeBoolean,
		Source:        domain.ScoreSourceAnnotation,
	}

	// Verify observation exists
	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), obsID).
		Return(&domain.Observation{ID: obsID}, nil)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, score *domain.Score) error {
			assert.Nil(t, score.TraceID)
			assert.Equal(t, &obsID, score.ObservationID)
			assert.Equal(t, true, score.Value)
			assert.Equal(t, domain.ScoreValueTypeBoolean, score.ValueType)
			return nil
		})

	score, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, domain.ScoreValueTypeBoolean, score.ValueType)
}

func TestScoreService_Create_Categorical(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "trace-123"
	input := service.CreateScoreInput{
		TraceID:   &traceID,
		Name:      "sentiment",
		Value:     "positive",
		ValueType: domain.ScoreValueTypeCategorical,
		Source:    domain.ScoreSourceEval,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), traceID).
		Return(&domain.Trace{ID: traceID}, nil)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, score *domain.Score) error {
			assert.Equal(t, "positive", score.Value)
			assert.Equal(t, domain.ScoreValueTypeCategorical, score.ValueType)
			return nil
		})

	score, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, domain.ScoreValueTypeCategorical, score.ValueType)
}

func TestScoreService_Create_ValidationError_MissingName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "trace-123"
	input := service.CreateScoreInput{
		TraceID:   &traceID,
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrNameRequired)
}

func TestScoreService_Create_ValidationError_MissingValue(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "trace-123"
	input := service.CreateScoreInput{
		TraceID:   &traceID,
		Name:      "score",
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrScoreValueRequired)
}

func TestScoreService_Create_ValidationError_MissingTarget(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	input := service.CreateScoreInput{
		Name:      "score",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrScoreTargetRequired)
}

func TestScoreService_Create_TraceNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "nonexistent"
	input := service.CreateScoreInput{
		TraceID:   &traceID,
		Name:      "score",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), traceID).
		Return(nil, repository.ErrNotFound)

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrTraceNotFound)
}

func TestScoreService_Create_ObservationNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	obsID := "nonexistent"
	input := service.CreateScoreInput{
		ObservationID: &obsID,
		Name:          "score",
		Value:         0.5,
		ValueType:     domain.ScoreValueTypeNumeric,
		Source:        domain.ScoreSourceAPI,
	}

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), obsID).
		Return(nil, repository.ErrNotFound)

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrObservationNotFound)
}

func TestScoreService_Create_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "trace-123"
	input := service.CreateScoreInput{
		TraceID:   &traceID,
		Name:      "score",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		Source:    domain.ScoreSourceAPI,
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), traceID).
		Return(&domain.Trace{ID: traceID}, nil)

	repoErr := errors.New("database error")
	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(repoErr)

	_, err := svc.Create(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestScoreService_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	expected := &domain.Score{
		ID:        "score-123",
		Name:      "accuracy",
		Value:     0.95,
		ValueType: domain.ScoreValueTypeNumeric,
		CreatedAt: time.Now().UTC(),
	}

	mockScoreRepo.EXPECT().
		GetByID(gomock.Any(), "score-123").
		Return(expected, nil)

	score, err := svc.GetByID(context.Background(), "score-123")

	require.NoError(t, err)
	assert.Equal(t, expected.ID, score.ID)
	assert.Equal(t, expected.Name, score.Name)
}

func TestScoreService_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	mockScoreRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByID(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrScoreNotFound)
}

func TestScoreService_GetByTraceID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	traceID := "trace-123"
	expected := []*domain.Score{
		{ID: "score-1", Name: "accuracy", TraceID: &traceID},
		{ID: "score-2", Name: "precision", TraceID: &traceID},
	}

	mockScoreRepo.EXPECT().
		GetByTraceID(gomock.Any(), traceID).
		Return(expected, nil)

	scores, err := svc.GetByTraceID(context.Background(), traceID)

	require.NoError(t, err)
	assert.Len(t, scores, 2)
}

func TestScoreService_GetByObservationID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	obsID := "obs-123"
	expected := []*domain.Score{
		{ID: "score-1", Name: "quality", ObservationID: &obsID},
	}

	mockScoreRepo.EXPECT().
		GetByObservationID(gomock.Any(), obsID).
		Return(expected, nil)

	scores, err := svc.GetByObservationID(context.Background(), obsID)

	require.NoError(t, err)
	assert.Len(t, scores, 1)
}

func TestScoreService_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	existing := &domain.Score{
		ID:        "score-123",
		Name:      "accuracy",
		Value:     0.5,
		ValueType: domain.ScoreValueTypeNumeric,
		CreatedAt: time.Now().UTC(),
	}

	comment := "Updated comment"
	input := service.UpdateScoreInput{
		Value:   0.9,
		Comment: &comment,
	}

	mockScoreRepo.EXPECT().
		GetByID(gomock.Any(), "score-123").
		Return(existing, nil)

	mockScoreRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, score *domain.Score) error {
			assert.Equal(t, 0.9, score.Value)
			assert.Equal(t, &comment, score.Comment)
			return nil
		})

	score, err := svc.Update(context.Background(), "score-123", input)

	require.NoError(t, err)
	assert.Equal(t, 0.9, score.Value)
}

func TestScoreService_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	input := service.UpdateScoreInput{
		Value: 0.9,
	}

	mockScoreRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Update(context.Background(), "nonexistent", input)

	assert.ErrorIs(t, err, service.ErrScoreNotFound)
}

func TestScoreService_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	mockScoreRepo.EXPECT().
		Delete(gomock.Any(), "score-123").
		Return(nil)

	err := svc.Delete(context.Background(), "score-123")

	assert.NoError(t, err)
}

func TestScoreService_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	svc := service.NewScoreService(mockScoreRepo, mockTraceRepo, mockObsRepo)

	mockScoreRepo.EXPECT().
		Delete(gomock.Any(), "nonexistent").
		Return(repository.ErrNotFound)

	err := svc.Delete(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrScoreNotFound)
}
