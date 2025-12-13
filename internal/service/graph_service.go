package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// graphService implements GraphService.
type graphService struct {
	graphRepo repository.GraphExecutionRepository
	traceRepo repository.TraceRepository
}

// NewGraphService creates a new GraphService.
func NewGraphService(graphRepo repository.GraphExecutionRepository, traceRepo repository.TraceRepository) GraphService {
	return &graphService{
		graphRepo: graphRepo,
		traceRepo: traceRepo,
	}
}

// Create creates a new graph execution.
func (s *graphService) Create(ctx context.Context, input CreateGraphExecutionInput) (*domain.GraphExecution, error) {
	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Verify trace exists
	_, err := s.traceRepo.GetByID(ctx, input.TraceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTraceNotFound
		}
		return nil, err
	}

	// Create graph execution
	exec := &domain.GraphExecution{
		ID:              uuid.New().String(),
		TraceID:         input.TraceID,
		GraphName:       input.GraphName,
		ThreadID:        input.ThreadID,
		GraphDefinition: input.GraphDefinition,
		InitialState:    input.InitialState,
		StartedAt:       time.Now().UTC(),
	}

	if err := s.graphRepo.Create(ctx, exec); err != nil {
		return nil, err
	}

	return exec, nil
}

// GetByID retrieves a graph execution by its ID.
func (s *graphService) GetByID(ctx context.Context, id string) (*domain.GraphExecution, error) {
	exec, err := s.graphRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrGraphExecutionNotFound
		}
		return nil, err
	}
	return exec, nil
}

// GetByTraceID retrieves graph execution for a trace.
func (s *graphService) GetByTraceID(ctx context.Context, traceID string) (*domain.GraphExecution, error) {
	exec, err := s.graphRepo.GetByTraceID(ctx, traceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrGraphExecutionNotFound
		}
		return nil, err
	}
	return exec, nil
}

// Update updates an existing graph execution.
func (s *graphService) Update(ctx context.Context, id string, input UpdateGraphExecutionInput) (*domain.GraphExecution, error) {
	// Get existing execution
	exec, err := s.graphRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrGraphExecutionNotFound
		}
		return nil, err
	}

	// Apply updates
	if input.FinalState != nil {
		exec.FinalState = input.FinalState
	}
	if input.EndedAt != nil {
		exec.EndedAt = input.EndedAt
	}
	if input.Error != nil {
		exec.Error = input.Error
	}

	if err := s.graphRepo.Update(ctx, exec); err != nil {
		return nil, err
	}

	return exec, nil
}

// Delete deletes a graph execution by its ID.
func (s *graphService) Delete(ctx context.Context, id string) error {
	err := s.graphRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrGraphExecutionNotFound
		}
		return err
	}
	return nil
}

// List retrieves graph executions matching the filter with pagination info.
func (s *graphService) List(ctx context.Context, input GraphListInput) (*ListResult[*domain.GraphExecution], error) {
	// Set defaults
	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	filter := repository.GraphExecutionFilter{
		ProjectID: input.ProjectID,
		TraceID:   input.TraceID,
		GraphName: input.GraphName,
		HasError:  input.HasError,
		Limit:     limit,
		Offset:    input.Offset,
	}

	executions, err := s.graphRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalCount, err := s.graphRepo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &ListResult[*domain.GraphExecution]{
		Items:      executions,
		TotalCount: totalCount,
		Limit:      limit,
		Offset:     input.Offset,
	}, nil
}

// SaveCheckpoint saves a checkpoint for a graph execution.
func (s *graphService) SaveCheckpoint(ctx context.Context, execID string, input CreateCheckpointInput) (*domain.Checkpoint, error) {
	checkpoint := &domain.Checkpoint{
		ID:         uuid.New().String(),
		ThreadID:   input.ThreadID,
		StepNumber: input.StepNumber,
		State:      input.State,
		Metadata:   input.Metadata,
		ParentID:   input.ParentID,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.graphRepo.SaveCheckpoint(ctx, execID, checkpoint); err != nil {
		return nil, err
	}

	return checkpoint, nil
}

// GetCheckpoints retrieves all checkpoints for a graph execution.
func (s *graphService) GetCheckpoints(ctx context.Context, execID string) ([]domain.Checkpoint, error) {
	return s.graphRepo.GetCheckpoints(ctx, execID)
}

// AddNodeExecution adds a node execution to a graph execution.
func (s *graphService) AddNodeExecution(ctx context.Context, execID string, input CreateNodeExecutionInput) (*domain.NodeExecution, error) {
	startedAt := time.Now().UTC()
	if input.StartedAt != nil {
		startedAt = *input.StartedAt
	}

	node := &domain.NodeExecution{
		ID:          uuid.New().String(),
		NodeName:    input.NodeName,
		InputState:  input.InputState,
		OutputState: input.OutputState,
		StateDeltas: input.StateDeltas,
		StartedAt:   startedAt,
		EndedAt:     input.EndedAt,
		Error:       input.Error,
	}

	if err := s.graphRepo.AddNodeExecution(ctx, execID, node); err != nil {
		return nil, err
	}

	return node, nil
}

// Ensure graphService implements GraphService.
var _ GraphService = (*graphService)(nil)
