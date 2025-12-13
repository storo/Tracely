package service_test

import (
	"context"
	"fmt"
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

func TestIngestionService_BatchIngest_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	// Setup expectations
	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1", Name: "Test"}, nil)

	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		Return(nil)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), gomock.Any()).
		Return(&domain.Trace{ID: "trace-1"}, nil).
		AnyTimes()

	mockObsRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		Return(nil)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(nil)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "test-trace",
					"project_id": "proj-1",
				},
			},
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "test-obs",
					"type":     "SPAN",
				},
			},
			{
				Type: "score",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "accuracy",
					"value":    0.95,
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 3, result.Processed)
	assert.Empty(t, result.Errors)
}

func TestIngestionService_BatchIngest_TraceEvents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1", Name: "Test"}, nil).
		Times(2)

	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Len(2)).
		Return(nil)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "trace-1",
					"project_id": "proj-1",
				},
			},
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "trace-2",
					"project_id": "proj-1",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 2, result.Processed)
	assert.Empty(t, result.Errors)
}

func TestIngestionService_BatchIngest_ObservationEvents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-1").
		Return(&domain.Trace{ID: "trace-1"}, nil).
		Times(2)

	mockObsRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Len(2)).
		Return(nil)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "span-1",
					"type":     "SPAN",
				},
			},
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "gen-1",
					"type":     "GENERATION",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 2, result.Processed)
	assert.Empty(t, result.Errors)
}

func TestIngestionService_BatchIngest_ScoreEvents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-1").
		Return(&domain.Trace{ID: "trace-1"}, nil).
		Times(2)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(nil).
		Times(2)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "score",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "accuracy",
					"value":    0.95,
				},
			},
			{
				Type: "score",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "latency",
					"value":    100,
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 2, result.Processed)
	assert.Empty(t, result.Errors)
}

func TestIngestionService_BatchIngest_PartialFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	// First project exists, second doesn't
	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1"}, nil)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-invalid").
		Return(nil, repository.ErrNotFound)

	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Len(1)).
		Return(nil)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "valid-trace",
					"project_id": "proj-1",
				},
			},
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "invalid-trace",
					"project_id": "proj-invalid",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
	assert.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "project not found")
}

func TestIngestionService_BatchIngest_EmptyBatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	// No repository calls expected for empty batch
	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	assert.Empty(t, result.Errors)
}

func TestIngestionService_BatchIngest_InvalidEventType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "invalid_type",
				Body: map[string]any{
					"name": "test",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	assert.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "invalid event type")
}

func TestIngestionService_BatchIngest_WithTimestamp(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1"}, nil)

	// Verify that the provided timestamp is used
	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, traces []*domain.Trace) error {
			require.Len(t, traces, 1)
			// Check that StartedAt is the provided timestamp (2023-01-15)
			assert.Equal(t, 2023, traces[0].StartedAt.Year())
			assert.Equal(t, time.January, traces[0].StartedAt.Month())
			assert.Equal(t, 15, traces[0].StartedAt.Day())
			return nil
		})

	ts := time.Date(2023, 1, 15, 10, 30, 0, 0, time.UTC)
	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type:      "trace",
				Timestamp: &ts,
				Body: map[string]any{
					"name":       "test-trace",
					"project_id": "proj-1",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestIngestionService_BatchIngest_MissingRequiredFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	tests := []struct {
		name          string
		event         service.BatchEventInput
		expectedError string
	}{
		{
			name: "trace missing name",
			event: service.BatchEventInput{
				Type: "trace",
				Body: map[string]any{
					"project_id": "proj-1",
				},
			},
			expectedError: "name is required",
		},
		{
			name: "trace missing project_id",
			event: service.BatchEventInput{
				Type: "trace",
				Body: map[string]any{
					"name": "test",
				},
			},
			expectedError: "project_id is required",
		},
		{
			name: "observation missing trace_id",
			event: service.BatchEventInput{
				Type: "observation",
				Body: map[string]any{
					"name": "test",
					"type": "SPAN",
				},
			},
			expectedError: "trace_id is required",
		},
		{
			name: "score missing name",
			event: service.BatchEventInput{
				Type: "score",
				Body: map[string]any{
					"trace_id": "t1",
					"value":    1.0,
				},
			},
			expectedError: "name is required",
		},
		{
			name: "score missing value",
			event: service.BatchEventInput{
				Type: "score",
				Body: map[string]any{
					"trace_id": "t1",
					"name":     "test",
				},
			},
			expectedError: "value is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := service.BatchIngestInput{
				Events: []service.BatchEventInput{tt.event},
			}

			result, err := svc.BatchIngest(context.Background(), input)

			require.NoError(t, err)
			assert.Equal(t, 0, result.Processed)
			require.Len(t, result.Errors, 1)
			assert.Contains(t, result.Errors[0], tt.expectedError)
		})
	}
}

func TestIngestionService_BatchIngest_TraceWithCustomID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1"}, nil)

	// Verify custom ID is preserved
	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, traces []*domain.Trace) error {
			require.Len(t, traces, 1)
			assert.Equal(t, "custom-trace-id", traces[0].ID)
			return nil
		})

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "trace",
				ID:   "custom-trace-id",
				Body: map[string]any{
					"name":       "test-trace",
					"project_id": "proj-1",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestIngestionService_BatchIngest_TraceWithOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1"}, nil)

	// Verify all optional fields are parsed
	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, traces []*domain.Trace) error {
			require.Len(t, traces, 1)
			trace := traces[0]
			assert.Equal(t, "session-123", *trace.SessionID)
			assert.Equal(t, "user-456", *trace.UserID)
			assert.NotNil(t, trace.Input)
			assert.NotNil(t, trace.Output)
			assert.NotNil(t, trace.Metadata)
			assert.Contains(t, trace.Tags, "tag1")
			assert.Contains(t, trace.Tags, "tag2")
			assert.Equal(t, domain.TraceStatusCompleted, trace.Status)
			return nil
		})

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "test-trace",
					"project_id": "proj-1",
					"session_id": "session-123",
					"user_id":    "user-456",
					"input":      map[string]any{"prompt": "hello"},
					"output":     map[string]any{"response": "world"},
					"metadata":   map[string]any{"key": "value"},
					"tags":       []any{"tag1", "tag2"},
					"status":     "COMPLETED",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestIngestionService_BatchIngest_TraceBatchCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockProjectRepo.EXPECT().
		GetByID(gomock.Any(), "proj-1").
		Return(&domain.Project{ID: "proj-1"}, nil)

	mockTraceRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		Return(fmt.Errorf("database error"))

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "trace",
				Body: map[string]any{
					"name":       "test-trace",
					"project_id": "proj-1",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "batch trace create failed")
}

func TestIngestionService_BatchIngest_ObservationTraceNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "non-existent-trace").
		Return(nil, repository.ErrNotFound)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "non-existent-trace",
					"name":     "test-obs",
					"type":     "SPAN",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "trace not found")
}

func TestIngestionService_BatchIngest_ObservationWithOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-1").
		Return(&domain.Trace{ID: "trace-1"}, nil)

	// Verify optional fields are parsed
	mockObsRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, obs []*domain.Observation) error {
			require.Len(t, obs, 1)
			o := obs[0]
			assert.Equal(t, "parent-123", *o.ParentID)
			assert.Equal(t, domain.ObservationLevelDebug, o.Level)
			assert.NotNil(t, o.Input)
			assert.NotNil(t, o.Output)
			assert.NotNil(t, o.Metadata)
			assert.Equal(t, "gpt-4", *o.Model)
			assert.NotNil(t, o.ModelParameters)
			assert.Equal(t, 100, o.Usage.InputTokens)
			assert.Equal(t, 50, o.Usage.OutputTokens)
			return nil
		})

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id":         "trace-1",
					"name":             "test-obs",
					"type":             "GENERATION",
					"parent_id":        "parent-123",
					"level":            "DEBUG",
					"input":            map[string]any{"prompt": "hello"},
					"output":           map[string]any{"response": "world"},
					"metadata":         map[string]any{"key": "value"},
					"model":            "gpt-4",
					"model_parameters": map[string]any{"temperature": 0.7},
					"usage": map[string]any{
						"input_tokens":  float64(100),
						"output_tokens": float64(50),
					},
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestIngestionService_BatchIngest_ObservationBatchCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-1").
		Return(&domain.Trace{ID: "trace-1"}, nil)

	mockObsRepo.EXPECT().
		BatchCreate(gomock.Any(), gomock.Any()).
		Return(fmt.Errorf("database error"))

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "test-obs",
					"type":     "SPAN",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "batch observation create failed")
}

func TestIngestionService_BatchIngest_ScoreWithObservationID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), "obs-1").
		Return(&domain.Observation{ID: "obs-1"}, nil)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, score *domain.Score) error {
			assert.Equal(t, "obs-1", *score.ObservationID)
			assert.Nil(t, score.TraceID)
			return nil
		})

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "score",
				Body: map[string]any{
					"observation_id": "obs-1",
					"name":           "accuracy",
					"value":          0.95,
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestIngestionService_BatchIngest_ScoreObservationNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockObsRepo.EXPECT().
		GetByID(gomock.Any(), "non-existent-obs").
		Return(nil, repository.ErrNotFound)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "score",
				Body: map[string]any{
					"observation_id": "non-existent-obs",
					"name":           "accuracy",
					"value":          0.95,
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "observation not found")
}

func TestIngestionService_BatchIngest_ScoreWithOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-1").
		Return(&domain.Trace{ID: "trace-1"}, nil)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, score *domain.Score) error {
			assert.Equal(t, domain.ScoreValueTypeNumeric, score.ValueType)
			assert.Equal(t, domain.ScoreSourceAnnotation, score.Source)
			assert.Equal(t, "Great job!", *score.Comment)
			return nil
		})

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "score",
				Body: map[string]any{
					"trace_id":   "trace-1",
					"name":       "accuracy",
					"value":      0.95,
					"value_type": "NUMERIC",
					"source":     "ANNOTATION",
					"comment":    "Great job!",
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 1, result.Processed)
}

func TestIngestionService_BatchIngest_ScoreCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-1").
		Return(&domain.Trace{ID: "trace-1"}, nil)

	mockScoreRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(fmt.Errorf("database error"))

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "score",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "accuracy",
					"value":    0.95,
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "database error")
}

func TestIngestionService_BatchIngest_ScoreMissingTarget(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	// Score without trace_id or observation_id
	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "score",
				Body: map[string]any{
					"name":  "accuracy",
					"value": 0.95,
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "trace_id or observation_id is required")
}

func TestIngestionService_BatchIngest_NilBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	tests := []struct {
		name      string
		eventType string
	}{
		{"trace with nil body", "trace"},
		{"observation with nil body", "observation"},
		{"score with nil body", "score"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := service.BatchIngestInput{
				Events: []service.BatchEventInput{
					{
						Type: tt.eventType,
						Body: nil,
					},
				},
			}

			result, err := svc.BatchIngest(context.Background(), input)

			require.NoError(t, err)
			assert.Equal(t, 0, result.Processed)
			require.Len(t, result.Errors, 1)
			assert.Contains(t, result.Errors[0], "body is required")
		})
	}
}

func TestIngestionService_BatchIngest_ScoreWithDifferentValueTypes(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{"numeric value", 0.95},
		{"integer value", 42},
		{"string value", "good"},
		{"boolean value", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
			mockObsRepo := mocks.NewMockObservationRepository(ctrl)
			mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
			mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

			svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

			mockTraceRepo.EXPECT().
				GetByID(gomock.Any(), "trace-1").
				Return(&domain.Trace{ID: "trace-1"}, nil)

			mockScoreRepo.EXPECT().
				Create(gomock.Any(), gomock.Any()).
				DoAndReturn(func(ctx context.Context, score *domain.Score) error {
					assert.Equal(t, tt.value, score.Value)
					return nil
				})

			input := service.BatchIngestInput{
				Events: []service.BatchEventInput{
					{
						Type: "score",
						Body: map[string]any{
							"trace_id": "trace-1",
							"name":     "test-score",
							"value":    tt.value,
						},
					},
				},
			}

			result, err := svc.BatchIngest(context.Background(), input)

			require.NoError(t, err)
			assert.Equal(t, 1, result.Processed)
		})
	}
}

func TestIngestionService_BatchIngest_ObservationMissingType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "trace-1",
					"name":     "test-obs",
					// missing "type"
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "type is required")
}

func TestIngestionService_BatchIngest_ObservationMissingName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	mockObsRepo := mocks.NewMockObservationRepository(ctrl)
	mockScoreRepo := mocks.NewMockScoreRepository(ctrl)
	mockProjectRepo := mocks.NewMockProjectRepository(ctrl)

	svc := service.NewIngestionService(mockTraceRepo, mockObsRepo, mockScoreRepo, mockProjectRepo)

	input := service.BatchIngestInput{
		Events: []service.BatchEventInput{
			{
				Type: "observation",
				Body: map[string]any{
					"trace_id": "trace-1",
					"type":     "SPAN",
					// missing "name"
				},
			},
		},
	}

	result, err := svc.BatchIngest(context.Background(), input)

	require.NoError(t, err)
	assert.Equal(t, 0, result.Processed)
	require.Len(t, result.Errors, 1)
	assert.Contains(t, result.Errors[0], "name is required")
}
