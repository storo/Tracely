package repository

import (
	"context"
	"time"

	"github.com/storo/tracely/internal/domain"
)

// TraceFilter defines filtering options for listing traces.
type TraceFilter struct {
	ProjectID     *string
	SessionID     *string
	UserID        *string
	Status        *domain.TraceStatus
	Name          *string
	Tags          []string
	StartedAfter  *time.Time
	StartedBefore *time.Time
	Limit         int
	Offset        int
}

// ObservationFilter defines filtering options for listing observations.
type ObservationFilter struct {
	TraceID  *string
	ParentID *string
	Type     *domain.ObservationType
	Name     *string
	Limit    int
	Offset   int
}

// ScoreFilter defines filtering options for listing scores.
type ScoreFilter struct {
	TraceID       *string
	ObservationID *string
	Name          *string
	Source        *domain.ScoreSource
	Limit         int
	Offset        int
}

// GraphExecutionFilter defines filtering options for listing graph executions.
type GraphExecutionFilter struct {
	ProjectID *string
	TraceID   *string
	GraphName *string
	HasError  *bool
	Limit     int
	Offset    int
}

// ProjectFilter defines filtering options for listing projects.
type ProjectFilter struct {
	Name   *string
	Limit  int
	Offset int
}

// TraceRepository defines the interface for trace data access.
type TraceRepository interface {
	// Create creates a new trace.
	Create(ctx context.Context, trace *domain.Trace) error

	// GetByID retrieves a trace by its ID.
	GetByID(ctx context.Context, id string) (*domain.Trace, error)

	// List retrieves traces matching the filter.
	List(ctx context.Context, filter TraceFilter) ([]*domain.Trace, error)

	// Update updates an existing trace.
	Update(ctx context.Context, trace *domain.Trace) error

	// Delete deletes a trace by its ID.
	Delete(ctx context.Context, id string) error

	// BatchCreate creates multiple traces in a single operation.
	BatchCreate(ctx context.Context, traces []*domain.Trace) error

	// Count returns the number of traces matching the filter.
	Count(ctx context.Context, filter TraceFilter) (int64, error)

	// CountByStatus returns the number of traces with a specific status for a project.
	CountByStatus(ctx context.Context, projectID string, status domain.TraceStatus) (int64, error)

	// AverageDuration returns the average duration in milliseconds for completed traces in a project.
	AverageDuration(ctx context.Context, projectID string) (float64, error)
}

// ObservationRepository defines the interface for observation data access.
type ObservationRepository interface {
	// Create creates a new observation.
	Create(ctx context.Context, obs *domain.Observation) error

	// GetByID retrieves an observation by its ID.
	GetByID(ctx context.Context, id string) (*domain.Observation, error)

	// GetByTraceID retrieves all observations for a trace.
	GetByTraceID(ctx context.Context, traceID string) ([]*domain.Observation, error)

	// List retrieves observations matching the filter.
	List(ctx context.Context, filter ObservationFilter) ([]*domain.Observation, error)

	// Update updates an existing observation.
	Update(ctx context.Context, obs *domain.Observation) error

	// Delete deletes an observation by its ID.
	Delete(ctx context.Context, id string) error

	// BatchCreate creates multiple observations in a single operation.
	BatchCreate(ctx context.Context, observations []*domain.Observation) error

	// DeleteByTraceID deletes all observations for a trace.
	DeleteByTraceID(ctx context.Context, traceID string) error

	// CountByProjectID returns the number of observations for all traces in a project.
	CountByProjectID(ctx context.Context, projectID string) (int64, error)

	// SumTokensByProjectID returns the total tokens used for all observations in a project.
	SumTokensByProjectID(ctx context.Context, projectID string) (int64, error)
}

// ScoreRepository defines the interface for score data access.
type ScoreRepository interface {
	// Create creates a new score.
	Create(ctx context.Context, score *domain.Score) error

	// GetByID retrieves a score by its ID.
	GetByID(ctx context.Context, id string) (*domain.Score, error)

	// List retrieves scores matching the filter.
	List(ctx context.Context, filter ScoreFilter) ([]*domain.Score, error)

	// Update updates an existing score.
	Update(ctx context.Context, score *domain.Score) error

	// Delete deletes a score by its ID.
	Delete(ctx context.Context, id string) error

	// GetByTraceID retrieves all scores for a trace.
	GetByTraceID(ctx context.Context, traceID string) ([]*domain.Score, error)

	// GetByObservationID retrieves all scores for an observation.
	GetByObservationID(ctx context.Context, observationID string) ([]*domain.Score, error)
}

// GraphExecutionRepository defines the interface for graph execution data access.
type GraphExecutionRepository interface {
	// Create creates a new graph execution.
	Create(ctx context.Context, exec *domain.GraphExecution) error

	// GetByID retrieves a graph execution by its ID.
	GetByID(ctx context.Context, id string) (*domain.GraphExecution, error)

	// GetByTraceID retrieves graph execution for a trace.
	GetByTraceID(ctx context.Context, traceID string) (*domain.GraphExecution, error)

	// List retrieves graph executions matching the filter.
	List(ctx context.Context, filter GraphExecutionFilter) ([]*domain.GraphExecution, error)

	// Count returns the number of graph executions matching the filter.
	Count(ctx context.Context, filter GraphExecutionFilter) (int64, error)

	// Update updates an existing graph execution.
	Update(ctx context.Context, exec *domain.GraphExecution) error

	// Delete deletes a graph execution by its ID.
	Delete(ctx context.Context, id string) error

	// SaveCheckpoint saves a checkpoint.
	SaveCheckpoint(ctx context.Context, execID string, checkpoint *domain.Checkpoint) error

	// GetCheckpoints retrieves all checkpoints for a graph execution.
	GetCheckpoints(ctx context.Context, execID string) ([]domain.Checkpoint, error)

	// AddNodeExecution adds a node execution to a graph execution.
	AddNodeExecution(ctx context.Context, execID string, node *domain.NodeExecution) error
}

// ProjectRepository defines the interface for project data access.
type ProjectRepository interface {
	// Create creates a new project.
	Create(ctx context.Context, project *domain.Project) error

	// GetByID retrieves a project by its ID.
	GetByID(ctx context.Context, id string) (*domain.Project, error)

	// GetByName retrieves a project by its name.
	GetByName(ctx context.Context, name string) (*domain.Project, error)

	// List retrieves projects matching the filter.
	List(ctx context.Context, filter ProjectFilter) ([]*domain.Project, error)

	// Count returns the number of projects matching the filter.
	Count(ctx context.Context, filter ProjectFilter) (int64, error)

	// Update updates an existing project.
	Update(ctx context.Context, project *domain.Project) error

	// Delete deletes a project by its ID.
	Delete(ctx context.Context, id string) error

	// GetByAPIKey retrieves a project by API key.
	GetByAPIKey(ctx context.Context, apiKey string) (*domain.Project, error)

	// AddAPIKey adds an API key to a project.
	AddAPIKey(ctx context.Context, projectID string, key *domain.APIKey) error

	// RevokeAPIKey revokes an API key.
	RevokeAPIKey(ctx context.Context, projectID, keyID string) error
}

// Repositories aggregates all repository interfaces.
type Repositories struct {
	Traces          TraceRepository
	Observations    ObservationRepository
	Scores          ScoreRepository
	GraphExecutions GraphExecutionRepository
	Projects        ProjectRepository
}
