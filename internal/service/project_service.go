package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// projectService implements ProjectService.
type projectService struct {
	projectRepo     repository.ProjectRepository
	traceRepo       repository.TraceRepository
	observationRepo repository.ObservationRepository
}

// NewProjectService creates a new ProjectService.
func NewProjectService(
	projectRepo repository.ProjectRepository,
	traceRepo repository.TraceRepository,
	observationRepo repository.ObservationRepository,
) ProjectService {
	return &projectService{
		projectRepo:     projectRepo,
		traceRepo:       traceRepo,
		observationRepo: observationRepo,
	}
}

// Create creates a new project.
func (s *projectService) Create(ctx context.Context, input CreateProjectInput) (*domain.Project, error) {
	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	project := &domain.Project{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Description: input.Description,
		Settings:    input.Settings,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// GetByID retrieves a project by its ID.
func (s *projectService) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	return project, nil
}

// GetByAPIKey retrieves a project by its API key.
func (s *projectService) GetByAPIKey(ctx context.Context, apiKey string) (*domain.Project, error) {
	project, err := s.projectRepo.GetByAPIKey(ctx, apiKey)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAPIKeyNotFound
		}
		return nil, err
	}
	return project, nil
}

// List retrieves projects matching the filter with pagination info.
func (s *projectService) List(ctx context.Context, input ProjectListInput) (*ListResult[*domain.Project], error) {
	// Set defaults
	limit := input.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	filter := repository.ProjectFilter{
		Name:   input.Name,
		Limit:  limit,
		Offset: input.Offset,
	}

	projects, err := s.projectRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Count total without pagination
	countFilter := repository.ProjectFilter{
		Name: input.Name,
	}
	total, err := s.projectRepo.Count(ctx, countFilter)
	if err != nil {
		return nil, err
	}

	return &ListResult[*domain.Project]{
		Items:      projects,
		TotalCount: total,
		Limit:      limit,
		Offset:     input.Offset,
	}, nil
}

// Update updates an existing project.
func (s *projectService) Update(ctx context.Context, id string, input UpdateProjectInput) (*domain.Project, error) {
	// Get existing project
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	// Apply updates
	if input.Name != nil {
		project.Name = *input.Name
	}
	if input.Description != nil {
		project.Description = input.Description
	}
	if input.Settings != nil {
		project.Settings = input.Settings
	}
	project.UpdatedAt = time.Now().UTC()

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// Delete deletes a project by its ID.
func (s *projectService) Delete(ctx context.Context, id string) error {
	err := s.projectRepo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProjectNotFound
		}
		return err
	}
	return nil
}

// CreateAPIKey creates a new API key for a project.
func (s *projectService) CreateAPIKey(ctx context.Context, projectID string, input CreateAPIKeyInput) (*domain.APIKey, error) {
	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Verify project exists
	_, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	// Create API key
	key := domain.NewAPIKey(input.Name, input.KeyType)

	if err := s.projectRepo.AddAPIKey(ctx, projectID, key); err != nil {
		return nil, err
	}

	return key, nil
}

// RevokeAPIKey revokes an API key.
func (s *projectService) RevokeAPIKey(ctx context.Context, projectID, keyID string) error {
	err := s.projectRepo.RevokeAPIKey(ctx, projectID, keyID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrAPIKeyNotFound
		}
		return err
	}
	return nil
}

// GetStats retrieves aggregated statistics for a project.
func (s *projectService) GetStats(ctx context.Context, projectID string) (*ProjectStats, error) {
	// Verify project exists
	_, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	// Get trace count
	traceFilter := repository.TraceFilter{ProjectID: &projectID}
	traceCount, err := s.traceRepo.Count(ctx, traceFilter)
	if err != nil {
		return nil, err
	}

	// Get error count
	errorCount, err := s.traceRepo.CountByStatus(ctx, projectID, domain.TraceStatusError)
	if err != nil {
		return nil, err
	}

	// Get average duration
	avgDuration, err := s.traceRepo.AverageDuration(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Get observation count
	obsCount, err := s.observationRepo.CountByProjectID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Get tokens used
	tokensUsed, err := s.observationRepo.SumTokensByProjectID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Calculate error rate
	var errorRate float64
	if traceCount > 0 {
		errorRate = (float64(errorCount) / float64(traceCount)) * 100
	}

	return &ProjectStats{
		TraceCount:       traceCount,
		ObservationCount: obsCount,
		ErrorCount:       errorCount,
		ErrorRate:        errorRate,
		AvgDurationMs:    avgDuration,
		TokensUsed:       tokensUsed,
	}, nil
}

// Ensure projectService implements ProjectService.
var _ ProjectService = (*projectService)(nil)
