package service

import (
	"context"

	"github.com/storo/tracely/internal/domain"
)

// TraceService defines the interface for trace business logic.
type TraceService interface {
	// Create creates a new trace.
	Create(ctx context.Context, input CreateTraceInput) (*domain.Trace, error)

	// GetByID retrieves a trace by its ID.
	GetByID(ctx context.Context, id string) (*domain.Trace, error)

	// List retrieves traces matching the filter with pagination info.
	List(ctx context.Context, input TraceListInput) (*ListResult[*domain.Trace], error)

	// Update updates an existing trace.
	Update(ctx context.Context, id string, input UpdateTraceInput) (*domain.Trace, error)

	// Delete deletes a trace by its ID.
	Delete(ctx context.Context, id string) error
}

// ObservationService defines the interface for observation business logic.
type ObservationService interface {
	// Create creates a new observation.
	Create(ctx context.Context, input CreateObservationInput) (*domain.Observation, error)

	// GetByID retrieves an observation by its ID.
	GetByID(ctx context.Context, id string) (*domain.Observation, error)

	// GetByTraceID retrieves all observations for a trace.
	GetByTraceID(ctx context.Context, traceID string) ([]*domain.Observation, error)

	// Update updates an existing observation.
	Update(ctx context.Context, id string, input UpdateObservationInput) (*domain.Observation, error)

	// Delete deletes an observation by its ID.
	Delete(ctx context.Context, id string) error
}

// ProjectService defines the interface for project business logic.
type ProjectService interface {
	// Create creates a new project.
	Create(ctx context.Context, input CreateProjectInput) (*domain.Project, error)

	// GetByID retrieves a project by its ID.
	GetByID(ctx context.Context, id string) (*domain.Project, error)

	// GetByAPIKey retrieves a project by its API key.
	GetByAPIKey(ctx context.Context, apiKey string) (*domain.Project, error)

	// List retrieves projects matching the filter with pagination info.
	List(ctx context.Context, input ProjectListInput) (*ListResult[*domain.Project], error)

	// Update updates an existing project.
	Update(ctx context.Context, id string, input UpdateProjectInput) (*domain.Project, error)

	// Delete deletes a project by its ID.
	Delete(ctx context.Context, id string) error

	// CreateAPIKey creates a new API key for a project.
	CreateAPIKey(ctx context.Context, projectID string, input CreateAPIKeyInput) (*domain.APIKey, error)

	// RevokeAPIKey revokes an API key.
	RevokeAPIKey(ctx context.Context, projectID, keyID string) error

	// GetStats retrieves aggregated statistics for a project.
	GetStats(ctx context.Context, projectID string) (*ProjectStats, error)
}

// ScoreService defines the interface for score business logic.
type ScoreService interface {
	// Create creates a new score.
	Create(ctx context.Context, input CreateScoreInput) (*domain.Score, error)

	// GetByID retrieves a score by its ID.
	GetByID(ctx context.Context, id string) (*domain.Score, error)

	// GetByTraceID retrieves all scores for a trace.
	GetByTraceID(ctx context.Context, traceID string) ([]*domain.Score, error)

	// GetByObservationID retrieves all scores for an observation.
	GetByObservationID(ctx context.Context, observationID string) ([]*domain.Score, error)

	// Update updates an existing score.
	Update(ctx context.Context, id string, input UpdateScoreInput) (*domain.Score, error)

	// Delete deletes a score by its ID.
	Delete(ctx context.Context, id string) error
}

// GraphService defines the interface for graph execution business logic.
type GraphService interface {
	// Create creates a new graph execution.
	Create(ctx context.Context, input CreateGraphExecutionInput) (*domain.GraphExecution, error)

	// GetByID retrieves a graph execution by its ID.
	GetByID(ctx context.Context, id string) (*domain.GraphExecution, error)

	// GetByTraceID retrieves graph execution for a trace.
	GetByTraceID(ctx context.Context, traceID string) (*domain.GraphExecution, error)

	// List retrieves graph executions matching the filter with pagination info.
	List(ctx context.Context, input GraphListInput) (*ListResult[*domain.GraphExecution], error)

	// Update updates an existing graph execution.
	Update(ctx context.Context, id string, input UpdateGraphExecutionInput) (*domain.GraphExecution, error)

	// Delete deletes a graph execution by its ID.
	Delete(ctx context.Context, id string) error

	// SaveCheckpoint saves a checkpoint for a graph execution.
	SaveCheckpoint(ctx context.Context, execID string, input CreateCheckpointInput) (*domain.Checkpoint, error)

	// GetCheckpoints retrieves all checkpoints for a graph execution.
	GetCheckpoints(ctx context.Context, execID string) ([]domain.Checkpoint, error)

	// AddNodeExecution adds a node execution to a graph execution.
	AddNodeExecution(ctx context.Context, execID string, input CreateNodeExecutionInput) (*domain.NodeExecution, error)
}

// IngestionService defines the interface for batch ingestion business logic.
type IngestionService interface {
	// BatchIngest processes a batch of events (traces, observations, scores).
	BatchIngest(ctx context.Context, input BatchIngestInput) (*BatchIngestResult, error)
}

// Services aggregates all service interfaces.
type Services struct {
	Traces       TraceService
	Observations ObservationService
	Projects     ProjectService
	Scores       ScoreService
	Graphs       GraphService
	Ingestion    IngestionService
}
