package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// observationService implements ObservationService.
type observationService struct {
	obsRepo   repository.ObservationRepository
	traceRepo repository.TraceRepository
}

// NewObservationService creates a new ObservationService.
func NewObservationService(obsRepo repository.ObservationRepository, traceRepo repository.TraceRepository) ObservationService {
	return &observationService{
		obsRepo:   obsRepo,
		traceRepo: traceRepo,
	}
}

// Create creates a new observation.
func (s *observationService) Create(ctx context.Context, input CreateObservationInput) (*domain.Observation, error) {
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

	// Set started time
	startedAt := time.Now().UTC()
	if input.StartedAt != nil {
		startedAt = *input.StartedAt
	}

	// Set default level
	level := domain.ObservationLevelInfo
	if input.Level != "" {
		level = input.Level
	}

	// Create observation
	obs := &domain.Observation{
		ID:              uuid.New().String(),
		TraceID:         input.TraceID,
		ParentID:        input.ParentID,
		Type:            input.Type,
		Name:            input.Name,
		Level:           level,
		Input:           input.Input,
		Output:          input.Output,
		Metadata:        input.Metadata,
		StartedAt:       startedAt,
		EndedAt:         input.EndedAt,
		Model:           input.Model,
		ModelParameters: input.ModelParameters,
		Usage:           input.Usage,
		GraphNode:       input.GraphNode,
		GraphState:      input.GraphState,
		CheckpointID:    input.CheckpointID,
		ThreadID:        input.ThreadID,
		StepNumber:      input.StepNumber,
	}

	if err := s.obsRepo.Create(ctx, obs); err != nil {
		return nil, err
	}

	return obs, nil
}

// GetByID retrieves an observation by its ID.
func (s *observationService) GetByID(ctx context.Context, id string) (*domain.Observation, error) {
	obs, err := s.obsRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrObservationNotFound
		}
		return nil, err
	}
	return obs, nil
}

// GetByTraceID retrieves all observations for a trace.
func (s *observationService) GetByTraceID(ctx context.Context, traceID string) ([]*domain.Observation, error) {
	return s.obsRepo.GetByTraceID(ctx, traceID)
}

// Update updates an existing observation.
func (s *observationService) Update(ctx context.Context, id string, input UpdateObservationInput) (*domain.Observation, error) {
	// Get existing observation
	obs, err := s.obsRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrObservationNotFound
		}
		return nil, err
	}

	// Apply updates
	if input.Name != nil {
		obs.Name = *input.Name
	}
	if input.Level != nil {
		obs.Level = *input.Level
	}
	if input.Output != nil {
		obs.Output = input.Output
	}
	if input.Metadata != nil {
		obs.Metadata = input.Metadata
	}
	if input.EndedAt != nil {
		obs.EndedAt = input.EndedAt
	}
	if input.Usage != nil {
		obs.Usage = input.Usage
	}
	if input.GraphState != nil {
		obs.GraphState = input.GraphState
	}

	if err := s.obsRepo.Update(ctx, obs); err != nil {
		return nil, err
	}

	return obs, nil
}

// Delete deletes an observation by its ID.
func (s *observationService) Delete(ctx context.Context, id string) error {
	err := s.obsRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrObservationNotFound
		}
		return err
	}
	return nil
}

// Ensure observationService implements ObservationService.
var _ ObservationService = (*observationService)(nil)
