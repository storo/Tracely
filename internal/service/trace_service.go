package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// traceService implements TraceService.
type traceService struct {
	traceRepo   repository.TraceRepository
	projectRepo repository.ProjectRepository
}

// NewTraceService creates a new TraceService.
func NewTraceService(traceRepo repository.TraceRepository, projectRepo repository.ProjectRepository) TraceService {
	return &traceService{
		traceRepo:   traceRepo,
		projectRepo: projectRepo,
	}
}

// Create creates a new trace.
func (s *traceService) Create(ctx context.Context, input CreateTraceInput) (*domain.Trace, error) {
	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Verify project exists
	_, err := s.projectRepo.GetByID(ctx, input.ProjectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	// Create trace
	trace := &domain.Trace{
		ID:        uuid.New().String(),
		Name:      input.Name,
		ProjectID: input.ProjectID,
		SessionID: input.SessionID,
		UserID:    input.UserID,
		Input:     input.Input,
		Metadata:  input.Metadata,
		Tags:      input.Tags,
		Status:    domain.TraceStatusRunning,
		StartedAt: time.Now().UTC(),
	}

	if err := s.traceRepo.Create(ctx, trace); err != nil {
		return nil, err
	}

	return trace, nil
}

// GetByID retrieves a trace by its ID.
func (s *traceService) GetByID(ctx context.Context, id string) (*domain.Trace, error) {
	trace, err := s.traceRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTraceNotFound
		}
		return nil, err
	}
	return trace, nil
}

// List retrieves traces matching the filter with pagination info.
func (s *traceService) List(ctx context.Context, input TraceListInput) (*ListResult[*domain.Trace], error) {
	filter := repository.TraceFilter{
		ProjectID:     input.ProjectID,
		SessionID:     input.SessionID,
		UserID:        input.UserID,
		Status:        input.Status,
		Name:          input.Name,
		Tags:          input.Tags,
		StartedAfter:  input.StartedAfter,
		StartedBefore: input.StartedBefore,
		Limit:         input.Limit,
		Offset:        input.Offset,
	}

	traces, err := s.traceRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	count, err := s.traceRepo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &ListResult[*domain.Trace]{
		Items:      traces,
		TotalCount: count,
		Limit:      input.Limit,
		Offset:     input.Offset,
	}, nil
}

// Update updates an existing trace.
func (s *traceService) Update(ctx context.Context, id string, input UpdateTraceInput) (*domain.Trace, error) {
	// Get existing trace
	trace, err := s.traceRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrTraceNotFound
		}
		return nil, err
	}

	// Apply updates
	if input.Name != nil {
		trace.Name = *input.Name
	}
	if input.Output != nil {
		trace.Output = input.Output
	}
	if input.Metadata != nil {
		trace.Metadata = input.Metadata
	}
	if input.Tags != nil {
		trace.Tags = input.Tags
	}
	if input.Status != nil {
		trace.Status = *input.Status
	}
	if input.EndedAt != nil {
		trace.EndedAt = input.EndedAt
	}

	if err := s.traceRepo.Update(ctx, trace); err != nil {
		return nil, err
	}

	return trace, nil
}

// Delete deletes a trace by its ID.
func (s *traceService) Delete(ctx context.Context, id string) error {
	err := s.traceRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrTraceNotFound
		}
		return err
	}
	return nil
}

// Ensure traceService implements TraceService.
var _ TraceService = (*traceService)(nil)
