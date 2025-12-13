package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// ingestionService implements IngestionService.
type ingestionService struct {
	traceRepo   repository.TraceRepository
	obsRepo     repository.ObservationRepository
	scoreRepo   repository.ScoreRepository
	projectRepo repository.ProjectRepository
}

// NewIngestionService creates a new IngestionService.
func NewIngestionService(
	traceRepo repository.TraceRepository,
	obsRepo repository.ObservationRepository,
	scoreRepo repository.ScoreRepository,
	projectRepo repository.ProjectRepository,
) IngestionService {
	return &ingestionService{
		traceRepo:   traceRepo,
		obsRepo:     obsRepo,
		scoreRepo:   scoreRepo,
		projectRepo: projectRepo,
	}
}

// BatchIngest processes a batch of events (traces, observations, scores).
func (s *ingestionService) BatchIngest(ctx context.Context, input BatchIngestInput) (*BatchIngestResult, error) {
	result := &BatchIngestResult{
		Processed: 0,
		Errors:    []string{},
	}

	// Group events by type
	var traceEvents []BatchEventInput
	var observationEvents []BatchEventInput
	var scoreEvents []BatchEventInput

	for i, event := range input.Events {
		eventType := domain.EventType(event.Type)
		if !eventType.IsValid() {
			result.Errors = append(result.Errors, fmt.Sprintf("event[%d]: invalid event type '%s'", i, event.Type))
			continue
		}

		switch eventType {
		case domain.EventTypeTrace:
			traceEvents = append(traceEvents, event)
		case domain.EventTypeObservation:
			observationEvents = append(observationEvents, event)
		case domain.EventTypeScore:
			scoreEvents = append(scoreEvents, event)
		}
	}

	// Process traces first (so observations can reference them)
	tracesProcessed, traceErrors := s.processTraces(ctx, traceEvents)
	result.Processed += tracesProcessed
	result.Errors = append(result.Errors, traceErrors...)

	// Process observations
	obsProcessed, obsErrors := s.processObservations(ctx, observationEvents)
	result.Processed += obsProcessed
	result.Errors = append(result.Errors, obsErrors...)

	// Process scores
	scoresProcessed, scoreErrors := s.processScores(ctx, scoreEvents)
	result.Processed += scoresProcessed
	result.Errors = append(result.Errors, scoreErrors...)

	return result, nil
}

// processTraces processes trace events.
func (s *ingestionService) processTraces(ctx context.Context, events []BatchEventInput) (int, []string) {
	if len(events) == 0 {
		return 0, nil
	}

	var traces []*domain.Trace
	var errors []string
	processedIDs := make(map[string]bool)

	for i, event := range events {
		trace, err := s.parseTraceEvent(event)
		if err != nil {
			errors = append(errors, fmt.Sprintf("trace[%d]: %v", i, err))
			continue
		}

		// Verify project exists
		_, err = s.projectRepo.GetByID(ctx, trace.ProjectID)
		if err != nil {
			errors = append(errors, fmt.Sprintf("trace[%d]: project not found", i))
			continue
		}

		traces = append(traces, trace)
		processedIDs[trace.ID] = true
	}

	if len(traces) == 0 {
		return 0, errors
	}

	// Batch create traces
	if err := s.traceRepo.BatchCreate(ctx, traces); err != nil {
		errors = append(errors, fmt.Sprintf("batch trace create failed: %v", err))
		return 0, errors
	}

	return len(traces), errors
}

// processObservations processes observation events.
func (s *ingestionService) processObservations(ctx context.Context, events []BatchEventInput) (int, []string) {
	if len(events) == 0 {
		return 0, nil
	}

	var observations []*domain.Observation
	var errors []string

	for i, event := range events {
		obs, err := s.parseObservationEvent(event)
		if err != nil {
			errors = append(errors, fmt.Sprintf("observation[%d]: %v", i, err))
			continue
		}

		// Verify trace exists
		_, err = s.traceRepo.GetByID(ctx, obs.TraceID)
		if err != nil {
			errors = append(errors, fmt.Sprintf("observation[%d]: trace not found", i))
			continue
		}

		observations = append(observations, obs)
	}

	if len(observations) == 0 {
		return 0, errors
	}

	// Batch create observations
	if err := s.obsRepo.BatchCreate(ctx, observations); err != nil {
		errors = append(errors, fmt.Sprintf("batch observation create failed: %v", err))
		return 0, errors
	}

	return len(observations), errors
}

// processScores processes score events.
func (s *ingestionService) processScores(ctx context.Context, events []BatchEventInput) (int, []string) {
	if len(events) == 0 {
		return 0, nil
	}

	var errors []string
	processed := 0

	for i, event := range events {
		score, err := s.parseScoreEvent(event)
		if err != nil {
			errors = append(errors, fmt.Sprintf("score[%d]: %v", i, err))
			continue
		}

		// Verify target exists
		if score.TraceID != nil {
			_, err = s.traceRepo.GetByID(ctx, *score.TraceID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("score[%d]: trace not found", i))
				continue
			}
		}

		if score.ObservationID != nil {
			_, err = s.obsRepo.GetByID(ctx, *score.ObservationID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("score[%d]: observation not found", i))
				continue
			}
		}

		// Create score individually (no batch method)
		if err := s.scoreRepo.Create(ctx, score); err != nil {
			errors = append(errors, fmt.Sprintf("score[%d]: %v", i, err))
			continue
		}

		processed++
	}

	return processed, errors
}

// parseTraceEvent converts a batch event to a Trace.
func (s *ingestionService) parseTraceEvent(event BatchEventInput) (*domain.Trace, error) {
	body := event.Body
	if body == nil {
		return nil, fmt.Errorf("body is required")
	}

	name, _ := body["name"].(string)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	projectID, _ := body["project_id"].(string)
	if projectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}

	trace := &domain.Trace{
		ID:        event.ID,
		Name:      name,
		ProjectID: projectID,
		Status:    domain.TraceStatusRunning,
		StartedAt: time.Now().UTC(),
	}

	// Generate ID if not provided
	if trace.ID == "" {
		trace.ID = uuid.New().String()
	}

	// Use provided timestamp if available
	if event.Timestamp != nil {
		trace.StartedAt = *event.Timestamp
	}

	// Parse optional fields
	if sessionID, ok := body["session_id"].(string); ok && sessionID != "" {
		trace.SessionID = &sessionID
	}
	if userID, ok := body["user_id"].(string); ok && userID != "" {
		trace.UserID = &userID
	}
	if input, ok := body["input"].(map[string]any); ok {
		trace.Input = input
	}
	if output, ok := body["output"].(map[string]any); ok {
		trace.Output = output
	}
	if metadata, ok := body["metadata"].(map[string]any); ok {
		trace.Metadata = metadata
	}
	if tags, ok := body["tags"].([]any); ok {
		for _, t := range tags {
			if tag, ok := t.(string); ok {
				trace.Tags = append(trace.Tags, tag)
			}
		}
	}
	if status, ok := body["status"].(string); ok {
		trace.Status = domain.TraceStatus(status)
	}

	return trace, nil
}

// parseObservationEvent converts a batch event to an Observation.
func (s *ingestionService) parseObservationEvent(event BatchEventInput) (*domain.Observation, error) {
	body := event.Body
	if body == nil {
		return nil, fmt.Errorf("body is required")
	}

	traceID, _ := body["trace_id"].(string)
	if traceID == "" {
		return nil, fmt.Errorf("trace_id is required")
	}

	name, _ := body["name"].(string)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	obsType, _ := body["type"].(string)
	if obsType == "" {
		return nil, fmt.Errorf("type is required")
	}

	obs := &domain.Observation{
		ID:        event.ID,
		TraceID:   traceID,
		Type:      domain.ObservationType(obsType),
		Name:      name,
		Level:     domain.ObservationLevelInfo,
		StartedAt: time.Now().UTC(),
	}

	// Generate ID if not provided
	if obs.ID == "" {
		obs.ID = uuid.New().String()
	}

	// Use provided timestamp if available
	if event.Timestamp != nil {
		obs.StartedAt = *event.Timestamp
	}

	// Parse optional fields
	if parentID, ok := body["parent_id"].(string); ok && parentID != "" {
		obs.ParentID = &parentID
	}
	if level, ok := body["level"].(string); ok {
		obs.Level = domain.ObservationLevel(level)
	}
	if input, ok := body["input"].(map[string]any); ok {
		obs.Input = input
	}
	if output, ok := body["output"].(map[string]any); ok {
		obs.Output = output
	}
	if metadata, ok := body["metadata"].(map[string]any); ok {
		obs.Metadata = metadata
	}
	if model, ok := body["model"].(string); ok && model != "" {
		obs.Model = &model
	}
	if modelParams, ok := body["model_parameters"].(map[string]any); ok {
		obs.ModelParameters = modelParams
	}

	// Parse usage metrics if present
	if usage, ok := body["usage"].(map[string]any); ok {
		usageMetrics := &domain.UsageMetrics{}
		if inputTokens, ok := usage["input_tokens"].(float64); ok {
			usageMetrics.InputTokens = int(inputTokens)
		}
		if outputTokens, ok := usage["output_tokens"].(float64); ok {
			usageMetrics.OutputTokens = int(outputTokens)
		}
		obs.Usage = usageMetrics
	}

	return obs, nil
}

// parseScoreEvent converts a batch event to a Score.
func (s *ingestionService) parseScoreEvent(event BatchEventInput) (*domain.Score, error) {
	body := event.Body
	if body == nil {
		return nil, fmt.Errorf("body is required")
	}

	name, _ := body["name"].(string)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	value := body["value"]
	if value == nil {
		return nil, fmt.Errorf("value is required")
	}

	score := &domain.Score{
		ID:        event.ID,
		Name:      name,
		Value:     value,
		CreatedAt: time.Now().UTC(),
	}

	// Generate ID if not provided
	if score.ID == "" {
		score.ID = uuid.New().String()
	}

	// Use provided timestamp if available
	if event.Timestamp != nil {
		score.CreatedAt = *event.Timestamp
	}

	// Parse trace_id or observation_id (at least one required)
	traceID, hasTraceID := body["trace_id"].(string)
	obsID, hasObsID := body["observation_id"].(string)

	if !hasTraceID && !hasObsID {
		return nil, fmt.Errorf("either trace_id or observation_id is required")
	}

	if hasTraceID && traceID != "" {
		score.TraceID = &traceID
	}
	if hasObsID && obsID != "" {
		score.ObservationID = &obsID
	}

	// Parse optional fields
	if valueType, ok := body["value_type"].(string); ok {
		score.ValueType = domain.ScoreValueType(valueType)
	}
	if source, ok := body["source"].(string); ok {
		score.Source = domain.ScoreSource(source)
	}
	if comment, ok := body["comment"].(string); ok && comment != "" {
		score.Comment = &comment
	}

	return score, nil
}

// Ensure ingestionService implements IngestionService.
var _ IngestionService = (*ingestionService)(nil)
