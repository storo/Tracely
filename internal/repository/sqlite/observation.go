package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// ObservationRepository implements repository.ObservationRepository for SQLite.
type ObservationRepository struct {
	db *DB
}

// NewObservationRepository creates a new SQLite observation repository.
func NewObservationRepository(db *DB) *ObservationRepository {
	return &ObservationRepository{db: db}
}

// Create creates a new observation.
func (r *ObservationRepository) Create(ctx context.Context, obs *domain.Observation) error {
	inputJSON, err := json.Marshal(obs.Input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	outputJSON, err := json.Marshal(obs.Output)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	metadataJSON, err := json.Marshal(obs.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	modelParamsJSON, err := json.Marshal(obs.ModelParameters)
	if err != nil {
		return fmt.Errorf("failed to marshal model_parameters: %w", err)
	}

	graphStateJSON, err := json.Marshal(obs.GraphState)
	if err != nil {
		return fmt.Errorf("failed to marshal graph_state: %w", err)
	}

	// Extract usage metrics
	var usageInputTokens, usageOutputTokens sql.NullInt64
	var usageTotalCost sql.NullFloat64
	if obs.Usage != nil {
		usageInputTokens = sql.NullInt64{Int64: int64(obs.Usage.InputTokens), Valid: true}
		usageOutputTokens = sql.NullInt64{Int64: int64(obs.Usage.OutputTokens), Valid: true}
		if obs.Usage.TotalCost != nil {
			usageTotalCost = sql.NullFloat64{Float64: *obs.Usage.TotalCost, Valid: true}
		}
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO observations (
			id, trace_id, parent_id, type, name, level,
			input, output, metadata, started_at, ended_at,
			model, model_parameters, usage_input_tokens, usage_output_tokens, usage_total_cost,
			completion_start_time, graph_node, graph_state, checkpoint_id, thread_id, step_number
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		obs.ID,
		obs.TraceID,
		obs.ParentID,
		string(obs.Type),
		obs.Name,
		string(obs.Level),
		string(inputJSON),
		string(outputJSON),
		string(metadataJSON),
		obs.StartedAt,
		obs.EndedAt,
		obs.Model,
		string(modelParamsJSON),
		usageInputTokens,
		usageOutputTokens,
		usageTotalCost,
		obs.CompletionStartTime,
		obs.GraphNode,
		string(graphStateJSON),
		obs.CheckpointID,
		obs.ThreadID,
		obs.StepNumber,
	)
	if err != nil {
		return fmt.Errorf("failed to insert observation: %w", err)
	}

	return nil
}

// GetByID retrieves an observation by its ID.
func (r *ObservationRepository) GetByID(ctx context.Context, id string) (*domain.Observation, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, trace_id, parent_id, type, name, level,
			input, output, metadata, started_at, ended_at,
			model, model_parameters, usage_input_tokens, usage_output_tokens, usage_total_cost,
			completion_start_time, graph_node, graph_state, checkpoint_id, thread_id, step_number
		FROM observations
		WHERE id = ?
	`, id)

	return r.scanObservation(row)
}

// GetByTraceID retrieves all observations for a trace.
func (r *ObservationRepository) GetByTraceID(ctx context.Context, traceID string) ([]*domain.Observation, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, trace_id, parent_id, type, name, level,
			input, output, metadata, started_at, ended_at,
			model, model_parameters, usage_input_tokens, usage_output_tokens, usage_total_cost,
			completion_start_time, graph_node, graph_state, checkpoint_id, thread_id, step_number
		FROM observations
		WHERE trace_id = ?
		ORDER BY started_at ASC
	`, traceID)
	if err != nil {
		return nil, fmt.Errorf("failed to query observations: %w", err)
	}
	defer rows.Close()

	return r.scanObservations(rows)
}

// List retrieves observations matching the filter.
func (r *ObservationRepository) List(ctx context.Context, filter repository.ObservationFilter) ([]*domain.Observation, error) {
	query := `SELECT id, trace_id, parent_id, type, name, level,
		input, output, metadata, started_at, ended_at,
		model, model_parameters, usage_input_tokens, usage_output_tokens, usage_total_cost,
		completion_start_time, graph_node, graph_state, checkpoint_id, thread_id, step_number
		FROM observations WHERE 1=1`
	args := []any{}

	if filter.TraceID != nil {
		query += " AND trace_id = ?"
		args = append(args, *filter.TraceID)
	}

	if filter.ParentID != nil {
		query += " AND parent_id = ?"
		args = append(args, *filter.ParentID)
	}

	if filter.Type != nil {
		query += " AND type = ?"
		args = append(args, string(*filter.Type))
	}

	if filter.Name != nil {
		query += " AND name LIKE ?"
		args = append(args, "%"+*filter.Name+"%")
	}

	query += " ORDER BY started_at DESC"

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}

	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query observations: %w", err)
	}
	defer rows.Close()

	return r.scanObservations(rows)
}

// Update updates an existing observation.
func (r *ObservationRepository) Update(ctx context.Context, obs *domain.Observation) error {
	inputJSON, err := json.Marshal(obs.Input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	outputJSON, err := json.Marshal(obs.Output)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	metadataJSON, err := json.Marshal(obs.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	modelParamsJSON, err := json.Marshal(obs.ModelParameters)
	if err != nil {
		return fmt.Errorf("failed to marshal model_parameters: %w", err)
	}

	graphStateJSON, err := json.Marshal(obs.GraphState)
	if err != nil {
		return fmt.Errorf("failed to marshal graph_state: %w", err)
	}

	// Extract usage metrics
	var usageInputTokens, usageOutputTokens sql.NullInt64
	var usageTotalCost sql.NullFloat64
	if obs.Usage != nil {
		usageInputTokens = sql.NullInt64{Int64: int64(obs.Usage.InputTokens), Valid: true}
		usageOutputTokens = sql.NullInt64{Int64: int64(obs.Usage.OutputTokens), Valid: true}
		if obs.Usage.TotalCost != nil {
			usageTotalCost = sql.NullFloat64{Float64: *obs.Usage.TotalCost, Valid: true}
		}
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE observations SET
			trace_id = ?, parent_id = ?, type = ?, name = ?, level = ?,
			input = ?, output = ?, metadata = ?, started_at = ?, ended_at = ?,
			model = ?, model_parameters = ?, usage_input_tokens = ?, usage_output_tokens = ?, usage_total_cost = ?,
			completion_start_time = ?, graph_node = ?, graph_state = ?, checkpoint_id = ?, thread_id = ?, step_number = ?
		WHERE id = ?
	`,
		obs.TraceID,
		obs.ParentID,
		string(obs.Type),
		obs.Name,
		string(obs.Level),
		string(inputJSON),
		string(outputJSON),
		string(metadataJSON),
		obs.StartedAt,
		obs.EndedAt,
		obs.Model,
		string(modelParamsJSON),
		usageInputTokens,
		usageOutputTokens,
		usageTotalCost,
		obs.CompletionStartTime,
		obs.GraphNode,
		string(graphStateJSON),
		obs.CheckpointID,
		obs.ThreadID,
		obs.StepNumber,
		obs.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update observation: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return repository.ErrNotFound
	}

	return nil
}

// Delete deletes an observation by its ID.
func (r *ObservationRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM observations WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete observation: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return repository.ErrNotFound
	}

	return nil
}

// BatchCreate creates multiple observations in a single operation.
func (r *ObservationRepository) BatchCreate(ctx context.Context, observations []*domain.Observation) error {
	if len(observations) == 0 {
		return nil
	}

	return r.db.Transaction(ctx, func(tx Tx) error {
		for _, obs := range observations {
			inputJSON, err := json.Marshal(obs.Input)
			if err != nil {
				return fmt.Errorf("failed to marshal input: %w", err)
			}

			outputJSON, err := json.Marshal(obs.Output)
			if err != nil {
				return fmt.Errorf("failed to marshal output: %w", err)
			}

			metadataJSON, err := json.Marshal(obs.Metadata)
			if err != nil {
				return fmt.Errorf("failed to marshal metadata: %w", err)
			}

			modelParamsJSON, err := json.Marshal(obs.ModelParameters)
			if err != nil {
				return fmt.Errorf("failed to marshal model_parameters: %w", err)
			}

			graphStateJSON, err := json.Marshal(obs.GraphState)
			if err != nil {
				return fmt.Errorf("failed to marshal graph_state: %w", err)
			}

			// Extract usage metrics
			var usageInputTokens, usageOutputTokens sql.NullInt64
			var usageTotalCost sql.NullFloat64
			if obs.Usage != nil {
				usageInputTokens = sql.NullInt64{Int64: int64(obs.Usage.InputTokens), Valid: true}
				usageOutputTokens = sql.NullInt64{Int64: int64(obs.Usage.OutputTokens), Valid: true}
				if obs.Usage.TotalCost != nil {
					usageTotalCost = sql.NullFloat64{Float64: *obs.Usage.TotalCost, Valid: true}
				}
			}

			_, err = tx.ExecContext(ctx, `
				INSERT INTO observations (
					id, trace_id, parent_id, type, name, level,
					input, output, metadata, started_at, ended_at,
					model, model_parameters, usage_input_tokens, usage_output_tokens, usage_total_cost,
					completion_start_time, graph_node, graph_state, checkpoint_id, thread_id, step_number
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`,
				obs.ID,
				obs.TraceID,
				obs.ParentID,
				string(obs.Type),
				obs.Name,
				string(obs.Level),
				string(inputJSON),
				string(outputJSON),
				string(metadataJSON),
				obs.StartedAt,
				obs.EndedAt,
				obs.Model,
				string(modelParamsJSON),
				usageInputTokens,
				usageOutputTokens,
				usageTotalCost,
				obs.CompletionStartTime,
				obs.GraphNode,
				string(graphStateJSON),
				obs.CheckpointID,
				obs.ThreadID,
				obs.StepNumber,
			)
			if err != nil {
				return fmt.Errorf("failed to insert observation: %w", err)
			}
		}
		return nil
	})
}

// DeleteByTraceID deletes all observations for a trace.
func (r *ObservationRepository) DeleteByTraceID(ctx context.Context, traceID string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM observations WHERE trace_id = ?", traceID)
	if err != nil {
		return fmt.Errorf("failed to delete observations: %w", err)
	}
	return nil
}

// scanObservation scans a single observation from a row.
func (r *ObservationRepository) scanObservation(row *sql.Row) (*domain.Observation, error) {
	var obs domain.Observation
	var parentID, model, graphNode, checkpointID, threadID sql.NullString
	var inputJSON, outputJSON, metadataJSON, modelParamsJSON, graphStateJSON string
	var obsType, level string
	var endedAt, completionStartTime sql.NullTime
	var usageInputTokens, usageOutputTokens sql.NullInt64
	var usageTotalCost sql.NullFloat64
	var stepNumber sql.NullInt64

	err := row.Scan(
		&obs.ID,
		&obs.TraceID,
		&parentID,
		&obsType,
		&obs.Name,
		&level,
		&inputJSON,
		&outputJSON,
		&metadataJSON,
		&obs.StartedAt,
		&endedAt,
		&model,
		&modelParamsJSON,
		&usageInputTokens,
		&usageOutputTokens,
		&usageTotalCost,
		&completionStartTime,
		&graphNode,
		&graphStateJSON,
		&checkpointID,
		&threadID,
		&stepNumber,
	)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan observation: %w", err)
	}

	return r.populateObservation(&obs, parentID, model, graphNode, checkpointID, threadID,
		inputJSON, outputJSON, metadataJSON, modelParamsJSON, graphStateJSON,
		obsType, level, endedAt, completionStartTime,
		usageInputTokens, usageOutputTokens, usageTotalCost, stepNumber)
}

// scanObservations scans multiple observations from rows.
func (r *ObservationRepository) scanObservations(rows *sql.Rows) ([]*domain.Observation, error) {
	var observations []*domain.Observation
	for rows.Next() {
		var obs domain.Observation
		var parentID, model, graphNode, checkpointID, threadID sql.NullString
		var inputJSON, outputJSON, metadataJSON, modelParamsJSON, graphStateJSON string
		var obsType, level string
		var endedAt, completionStartTime sql.NullTime
		var usageInputTokens, usageOutputTokens sql.NullInt64
		var usageTotalCost sql.NullFloat64
		var stepNumber sql.NullInt64

		err := rows.Scan(
			&obs.ID,
			&obs.TraceID,
			&parentID,
			&obsType,
			&obs.Name,
			&level,
			&inputJSON,
			&outputJSON,
			&metadataJSON,
			&obs.StartedAt,
			&endedAt,
			&model,
			&modelParamsJSON,
			&usageInputTokens,
			&usageOutputTokens,
			&usageTotalCost,
			&completionStartTime,
			&graphNode,
			&graphStateJSON,
			&checkpointID,
			&threadID,
			&stepNumber,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan observation: %w", err)
		}

		populated, err := r.populateObservation(&obs, parentID, model, graphNode, checkpointID, threadID,
			inputJSON, outputJSON, metadataJSON, modelParamsJSON, graphStateJSON,
			obsType, level, endedAt, completionStartTime,
			usageInputTokens, usageOutputTokens, usageTotalCost, stepNumber)
		if err != nil {
			return nil, err
		}
		observations = append(observations, populated)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate observations: %w", err)
	}

	return observations, nil
}

// populateObservation populates the observation fields from scanned values.
func (r *ObservationRepository) populateObservation(
	obs *domain.Observation,
	parentID, model, graphNode, checkpointID, threadID sql.NullString,
	inputJSON, outputJSON, metadataJSON, modelParamsJSON, graphStateJSON string,
	obsType, level string,
	endedAt, completionStartTime sql.NullTime,
	usageInputTokens, usageOutputTokens sql.NullInt64,
	usageTotalCost sql.NullFloat64,
	stepNumber sql.NullInt64,
) (*domain.Observation, error) {
	if parentID.Valid {
		obs.ParentID = &parentID.String
	}
	if model.Valid {
		obs.Model = &model.String
	}
	if graphNode.Valid {
		obs.GraphNode = &graphNode.String
	}
	if checkpointID.Valid {
		obs.CheckpointID = &checkpointID.String
	}
	if threadID.Valid {
		obs.ThreadID = &threadID.String
	}

	obs.Type = domain.ObservationType(obsType)
	obs.Level = domain.ObservationLevel(level)

	if endedAt.Valid {
		obs.EndedAt = &endedAt.Time
	}
	if completionStartTime.Valid {
		obs.CompletionStartTime = &completionStartTime.Time
	}
	if stepNumber.Valid {
		sn := int(stepNumber.Int64)
		obs.StepNumber = &sn
	}

	// Build usage metrics if any field is set
	if usageInputTokens.Valid || usageOutputTokens.Valid || usageTotalCost.Valid {
		obs.Usage = &domain.UsageMetrics{}
		if usageInputTokens.Valid {
			obs.Usage.InputTokens = int(usageInputTokens.Int64)
		}
		if usageOutputTokens.Valid {
			obs.Usage.OutputTokens = int(usageOutputTokens.Int64)
		}
		if usageTotalCost.Valid {
			obs.Usage.TotalCost = &usageTotalCost.Float64
		}
	}

	// Unmarshal JSON fields
	if inputJSON != "" && inputJSON != "null" {
		if err := json.Unmarshal([]byte(inputJSON), &obs.Input); err != nil {
			return nil, fmt.Errorf("failed to unmarshal input: %w", err)
		}
	}

	if outputJSON != "" && outputJSON != "null" {
		if err := json.Unmarshal([]byte(outputJSON), &obs.Output); err != nil {
			return nil, fmt.Errorf("failed to unmarshal output: %w", err)
		}
	}

	if metadataJSON != "" && metadataJSON != "null" {
		if err := json.Unmarshal([]byte(metadataJSON), &obs.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	if modelParamsJSON != "" && modelParamsJSON != "null" {
		if err := json.Unmarshal([]byte(modelParamsJSON), &obs.ModelParameters); err != nil {
			return nil, fmt.Errorf("failed to unmarshal model_parameters: %w", err)
		}
	}

	if graphStateJSON != "" && graphStateJSON != "null" {
		if err := json.Unmarshal([]byte(graphStateJSON), &obs.GraphState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal graph_state: %w", err)
		}
	}

	return obs, nil
}

// CountByProjectID returns the number of observations for all traces in a project.
func (r *ObservationRepository) CountByProjectID(ctx context.Context, projectID string) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(o.id)
		FROM observations o
		INNER JOIN traces t ON o.trace_id = t.id
		WHERE t.project_id = ?
	`, projectID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count observations by project: %w", err)
	}
	return count, nil
}

// SumTokensByProjectID returns the total tokens used for all observations in a project.
func (r *ObservationRepository) SumTokensByProjectID(ctx context.Context, projectID string) (int64, error) {
	var totalTokens sql.NullInt64
	err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(COALESCE(o.usage_input_tokens, 0) + COALESCE(o.usage_output_tokens, 0)), 0)
		FROM observations o
		INNER JOIN traces t ON o.trace_id = t.id
		WHERE t.project_id = ?
	`, projectID).Scan(&totalTokens)
	if err != nil {
		return 0, fmt.Errorf("failed to sum tokens by project: %w", err)
	}
	if !totalTokens.Valid {
		return 0, nil
	}
	return totalTokens.Int64, nil
}

// Ensure ObservationRepository implements repository.ObservationRepository.
var _ repository.ObservationRepository = (*ObservationRepository)(nil)
