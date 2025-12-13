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

func TestGraphService_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.CreateGraphExecutionInput{
		TraceID:         "trace-123",
		GraphName:       "chat-agent",
		ThreadID:        "thread-456",
		GraphDefinition: map[string]any{"nodes": []any{"start", "agent", "end"}},
		InitialState:    map[string]any{"messages": []any{}},
	}

	// Verify trace exists
	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123"}, nil)

	// Create graph execution
	mockGraphRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, exec *domain.GraphExecution) error {
			assert.NotEmpty(t, exec.ID)
			assert.Equal(t, input.TraceID, exec.TraceID)
			assert.Equal(t, input.GraphName, exec.GraphName)
			assert.Equal(t, input.ThreadID, exec.ThreadID)
			assert.Equal(t, input.GraphDefinition, exec.GraphDefinition)
			assert.Equal(t, input.InitialState, exec.InitialState)
			assert.False(t, exec.StartedAt.IsZero())
			return nil
		})

	exec, err := svc.Create(context.Background(), input)

	require.NoError(t, err)
	assert.NotEmpty(t, exec.ID)
	assert.Equal(t, input.GraphName, exec.GraphName)
}

func TestGraphService_Create_ValidationError_MissingTraceID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.CreateGraphExecutionInput{
		GraphName: "chat-agent",
		ThreadID:  "thread-456",
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrTraceIDRequired)
}

func TestGraphService_Create_ValidationError_MissingGraphName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.CreateGraphExecutionInput{
		TraceID:  "trace-123",
		ThreadID: "thread-456",
	}

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrGraphNameRequired)
}

func TestGraphService_Create_TraceNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.CreateGraphExecutionInput{
		TraceID:   "nonexistent",
		GraphName: "chat-agent",
		ThreadID:  "thread-456",
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Create(context.Background(), input)

	assert.ErrorIs(t, err, service.ErrTraceNotFound)
}

func TestGraphService_Create_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.CreateGraphExecutionInput{
		TraceID:   "trace-123",
		GraphName: "chat-agent",
		ThreadID:  "thread-456",
	}

	mockTraceRepo.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(&domain.Trace{ID: "trace-123"}, nil)

	repoErr := errors.New("database error")
	mockGraphRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(repoErr)

	_, err := svc.Create(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestGraphService_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	expected := &domain.GraphExecution{
		ID:        "exec-123",
		TraceID:   "trace-123",
		GraphName: "chat-agent",
		ThreadID:  "thread-456",
		StartedAt: time.Now().UTC(),
	}

	mockGraphRepo.EXPECT().
		GetByID(gomock.Any(), "exec-123").
		Return(expected, nil)

	exec, err := svc.GetByID(context.Background(), "exec-123")

	require.NoError(t, err)
	assert.Equal(t, expected.ID, exec.ID)
	assert.Equal(t, expected.GraphName, exec.GraphName)
}

func TestGraphService_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	mockGraphRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByID(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrGraphExecutionNotFound)
}

func TestGraphService_GetByTraceID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	expected := &domain.GraphExecution{
		ID:        "exec-123",
		TraceID:   "trace-123",
		GraphName: "chat-agent",
	}

	mockGraphRepo.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return(expected, nil)

	exec, err := svc.GetByTraceID(context.Background(), "trace-123")

	require.NoError(t, err)
	assert.Equal(t, expected.ID, exec.ID)
}

func TestGraphService_GetByTraceID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	mockGraphRepo.EXPECT().
		GetByTraceID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.GetByTraceID(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrGraphExecutionNotFound)
}

func TestGraphService_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	existing := &domain.GraphExecution{
		ID:        "exec-123",
		TraceID:   "trace-123",
		GraphName: "chat-agent",
		StartedAt: time.Now().UTC(),
	}

	now := time.Now().UTC()
	input := service.UpdateGraphExecutionInput{
		FinalState: map[string]any{"result": "done"},
		EndedAt:    &now,
	}

	mockGraphRepo.EXPECT().
		GetByID(gomock.Any(), "exec-123").
		Return(existing, nil)

	mockGraphRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, exec *domain.GraphExecution) error {
			assert.Equal(t, map[string]any{"result": "done"}, exec.FinalState)
			assert.NotNil(t, exec.EndedAt)
			return nil
		})

	exec, err := svc.Update(context.Background(), "exec-123", input)

	require.NoError(t, err)
	assert.NotNil(t, exec.FinalState)
}

func TestGraphService_Update_WithError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	existing := &domain.GraphExecution{
		ID:        "exec-123",
		TraceID:   "trace-123",
		GraphName: "chat-agent",
		StartedAt: time.Now().UTC(),
	}

	errorMsg := "Node 'agent' failed: timeout"
	now := time.Now().UTC()
	input := service.UpdateGraphExecutionInput{
		EndedAt: &now,
		Error:   &errorMsg,
	}

	mockGraphRepo.EXPECT().
		GetByID(gomock.Any(), "exec-123").
		Return(existing, nil)

	mockGraphRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, exec *domain.GraphExecution) error {
			assert.NotNil(t, exec.Error)
			assert.Equal(t, errorMsg, *exec.Error)
			return nil
		})

	exec, err := svc.Update(context.Background(), "exec-123", input)

	require.NoError(t, err)
	assert.NotNil(t, exec.Error)
}

func TestGraphService_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.UpdateGraphExecutionInput{
		FinalState: map[string]any{"result": "done"},
	}

	mockGraphRepo.EXPECT().
		GetByID(gomock.Any(), "nonexistent").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Update(context.Background(), "nonexistent", input)

	assert.ErrorIs(t, err, service.ErrGraphExecutionNotFound)
}

func TestGraphService_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	mockGraphRepo.EXPECT().
		Delete(gomock.Any(), "exec-123").
		Return(nil)

	err := svc.Delete(context.Background(), "exec-123")

	assert.NoError(t, err)
}

func TestGraphService_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	mockGraphRepo.EXPECT().
		Delete(gomock.Any(), "nonexistent").
		Return(repository.ErrNotFound)

	err := svc.Delete(context.Background(), "nonexistent")

	assert.ErrorIs(t, err, service.ErrGraphExecutionNotFound)
}

func TestGraphService_SaveCheckpoint_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.CreateCheckpointInput{
		ThreadID:   "thread-123",
		StepNumber: 1,
		State:      map[string]any{"messages": []any{"hello"}},
		Metadata:   map[string]any{"node": "agent"},
	}

	mockGraphRepo.EXPECT().
		SaveCheckpoint(gomock.Any(), "exec-123", gomock.Any()).
		DoAndReturn(func(ctx context.Context, execID string, cp *domain.Checkpoint) error {
			assert.NotEmpty(t, cp.ID)
			assert.Equal(t, input.ThreadID, cp.ThreadID)
			assert.Equal(t, input.StepNumber, cp.StepNumber)
			assert.Equal(t, input.State, cp.State)
			assert.Equal(t, input.Metadata, cp.Metadata)
			return nil
		})

	checkpoint, err := svc.SaveCheckpoint(context.Background(), "exec-123", input)

	require.NoError(t, err)
	assert.NotEmpty(t, checkpoint.ID)
	assert.Equal(t, input.StepNumber, checkpoint.StepNumber)
}

func TestGraphService_SaveCheckpoint_WithParent(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	parentID := "parent-cp-123"
	input := service.CreateCheckpointInput{
		ThreadID:   "thread-123",
		StepNumber: 2,
		State:      map[string]any{"step": 2},
		ParentID:   &parentID,
	}

	mockGraphRepo.EXPECT().
		SaveCheckpoint(gomock.Any(), "exec-123", gomock.Any()).
		DoAndReturn(func(ctx context.Context, execID string, cp *domain.Checkpoint) error {
			assert.Equal(t, &parentID, cp.ParentID)
			return nil
		})

	checkpoint, err := svc.SaveCheckpoint(context.Background(), "exec-123", input)

	require.NoError(t, err)
	assert.Equal(t, &parentID, checkpoint.ParentID)
}

func TestGraphService_GetCheckpoints_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	expected := []domain.Checkpoint{
		{ID: "cp-1", ThreadID: "thread-123", StepNumber: 1},
		{ID: "cp-2", ThreadID: "thread-123", StepNumber: 2},
	}

	mockGraphRepo.EXPECT().
		GetCheckpoints(gomock.Any(), "exec-123").
		Return(expected, nil)

	checkpoints, err := svc.GetCheckpoints(context.Background(), "exec-123")

	require.NoError(t, err)
	assert.Len(t, checkpoints, 2)
}

func TestGraphService_AddNodeExecution_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	now := time.Now().UTC()
	input := service.CreateNodeExecutionInput{
		NodeName:    "agent",
		InputState:  map[string]any{"messages": []any{"hello"}},
		OutputState: map[string]any{"messages": []any{"hello", "hi there"}},
		StateDeltas: []domain.StateDelta{
			{Key: "messages", Operation: "append", NewValue: "hi there"},
		},
		StartedAt: &now,
		EndedAt:   &now,
	}

	mockGraphRepo.EXPECT().
		AddNodeExecution(gomock.Any(), "exec-123", gomock.Any()).
		DoAndReturn(func(ctx context.Context, execID string, node *domain.NodeExecution) error {
			assert.NotEmpty(t, node.ID)
			assert.Equal(t, input.NodeName, node.NodeName)
			assert.Equal(t, input.InputState, node.InputState)
			assert.Equal(t, input.OutputState, node.OutputState)
			assert.Len(t, node.StateDeltas, 1)
			return nil
		})

	node, err := svc.AddNodeExecution(context.Background(), "exec-123", input)

	require.NoError(t, err)
	assert.NotEmpty(t, node.ID)
	assert.Equal(t, input.NodeName, node.NodeName)
}

func TestGraphService_AddNodeExecution_WithError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	errorMsg := "API rate limit exceeded"
	now := time.Now().UTC()
	input := service.CreateNodeExecutionInput{
		NodeName:  "api-call",
		StartedAt: &now,
		EndedAt:   &now,
		Error:     &errorMsg,
	}

	mockGraphRepo.EXPECT().
		AddNodeExecution(gomock.Any(), "exec-123", gomock.Any()).
		DoAndReturn(func(ctx context.Context, execID string, node *domain.NodeExecution) error {
			assert.NotNil(t, node.Error)
			assert.Equal(t, errorMsg, *node.Error)
			return nil
		})

	node, err := svc.AddNodeExecution(context.Background(), "exec-123", input)

	require.NoError(t, err)
	assert.NotNil(t, node.Error)
}

func TestGraphService_List_WithPagination(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	executions := []*domain.GraphExecution{
		{ID: "exec-1", GraphName: "agent-1"},
		{ID: "exec-2", GraphName: "agent-2"},
	}

	input := service.GraphListInput{
		Limit:  10,
		Offset: 20,
	}

	mockGraphRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, filter repository.GraphExecutionFilter) ([]*domain.GraphExecution, error) {
			assert.Equal(t, 10, filter.Limit)
			assert.Equal(t, 20, filter.Offset)
			return executions, nil
		})

	mockGraphRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(50), nil)

	result, err := svc.List(context.Background(), input)

	require.NoError(t, err)
	assert.Len(t, result.Items, 2)
	assert.Equal(t, int64(50), result.TotalCount)
	assert.Equal(t, 10, result.Limit)
	assert.Equal(t, 20, result.Offset)
}

func TestGraphService_List_DefaultLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	tests := []struct {
		name          string
		inputLimit    int
		expectedLimit int
	}{
		{"zero limit defaults to 20", 0, 20},
		{"negative limit defaults to 20", -5, 20},
		{"over 100 capped to 100", 200, 100},
		{"valid limit preserved", 50, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := service.GraphListInput{
				Limit: tt.inputLimit,
			}

			mockGraphRepo.EXPECT().
				List(gomock.Any(), gomock.Any()).
				DoAndReturn(func(ctx context.Context, filter repository.GraphExecutionFilter) ([]*domain.GraphExecution, error) {
					assert.Equal(t, tt.expectedLimit, filter.Limit)
					return []*domain.GraphExecution{}, nil
				})

			mockGraphRepo.EXPECT().
				Count(gomock.Any(), gomock.Any()).
				Return(int64(0), nil)

			result, err := svc.List(context.Background(), input)

			require.NoError(t, err)
			assert.Equal(t, tt.expectedLimit, result.Limit)
		})
	}
}

func TestGraphService_List_WithFilters(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	projectID := "project-123"
	traceID := "trace-456"
	graphName := "research-agent"
	hasError := true

	input := service.GraphListInput{
		ProjectID: &projectID,
		TraceID:   &traceID,
		GraphName: &graphName,
		HasError:  &hasError,
		Limit:     25,
	}

	mockGraphRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, filter repository.GraphExecutionFilter) ([]*domain.GraphExecution, error) {
			assert.Equal(t, &projectID, filter.ProjectID)
			assert.Equal(t, &traceID, filter.TraceID)
			assert.Equal(t, &graphName, filter.GraphName)
			assert.Equal(t, &hasError, filter.HasError)
			assert.Equal(t, 25, filter.Limit)
			return []*domain.GraphExecution{
				{ID: "exec-1", GraphName: graphName},
			}, nil
		})

	mockGraphRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(1), nil)

	result, err := svc.List(context.Background(), input)

	require.NoError(t, err)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, int64(1), result.TotalCount)
}

func TestGraphService_List_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.GraphListInput{Limit: 10}

	mockGraphRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("database error"))

	_, err := svc.List(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database error")
}

func TestGraphService_List_CountError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockGraphRepo := mocks.NewMockGraphExecutionRepository(ctrl)
	mockTraceRepo := mocks.NewMockTraceRepository(ctrl)
	svc := service.NewGraphService(mockGraphRepo, mockTraceRepo)

	input := service.GraphListInput{Limit: 10}

	mockGraphRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]*domain.GraphExecution{}, nil)

	mockGraphRepo.EXPECT().
		Count(gomock.Any(), gomock.Any()).
		Return(int64(0), errors.New("count error"))

	_, err := svc.List(context.Background(), input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "count error")
}
