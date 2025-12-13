package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// scoreService implements ScoreService.
type scoreService struct {
	scoreRepo repository.ScoreRepository
	traceRepo repository.TraceRepository
	obsRepo   repository.ObservationRepository
}

// NewScoreService creates a new ScoreService.
func NewScoreService(
	scoreRepo repository.ScoreRepository,
	traceRepo repository.TraceRepository,
	obsRepo repository.ObservationRepository,
) ScoreService {
	return &scoreService{
		scoreRepo: scoreRepo,
		traceRepo: traceRepo,
		obsRepo:   obsRepo,
	}
}

// Create creates a new score.
func (s *scoreService) Create(ctx context.Context, input CreateScoreInput) (*domain.Score, error) {
	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Verify target exists
	if input.TraceID != nil {
		_, err := s.traceRepo.GetByID(ctx, *input.TraceID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrTraceNotFound
			}
			return nil, err
		}
	}

	if input.ObservationID != nil {
		_, err := s.obsRepo.GetByID(ctx, *input.ObservationID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrObservationNotFound
			}
			return nil, err
		}
	}

	// Create score
	score := &domain.Score{
		ID:            uuid.New().String(),
		TraceID:       input.TraceID,
		ObservationID: input.ObservationID,
		Name:          input.Name,
		Value:         input.Value,
		ValueType:     input.ValueType,
		Source:        input.Source,
		Comment:       input.Comment,
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.scoreRepo.Create(ctx, score); err != nil {
		return nil, err
	}

	return score, nil
}

// GetByID retrieves a score by its ID.
func (s *scoreService) GetByID(ctx context.Context, id string) (*domain.Score, error) {
	score, err := s.scoreRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrScoreNotFound
		}
		return nil, err
	}
	return score, nil
}

// GetByTraceID retrieves all scores for a trace.
func (s *scoreService) GetByTraceID(ctx context.Context, traceID string) ([]*domain.Score, error) {
	return s.scoreRepo.GetByTraceID(ctx, traceID)
}

// GetByObservationID retrieves all scores for an observation.
func (s *scoreService) GetByObservationID(ctx context.Context, observationID string) ([]*domain.Score, error) {
	return s.scoreRepo.GetByObservationID(ctx, observationID)
}

// Update updates an existing score.
func (s *scoreService) Update(ctx context.Context, id string, input UpdateScoreInput) (*domain.Score, error) {
	// Get existing score
	score, err := s.scoreRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrScoreNotFound
		}
		return nil, err
	}

	// Apply updates
	if input.Value != nil {
		score.Value = input.Value
	}
	if input.Comment != nil {
		score.Comment = input.Comment
	}

	if err := s.scoreRepo.Update(ctx, score); err != nil {
		return nil, err
	}

	return score, nil
}

// Delete deletes a score by its ID.
func (s *scoreService) Delete(ctx context.Context, id string) error {
	err := s.scoreRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrScoreNotFound
		}
		return err
	}
	return nil
}

// Ensure scoreService implements ScoreService.
var _ ScoreService = (*scoreService)(nil)
