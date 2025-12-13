package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// GraphExecutionRepository implements repository.GraphExecutionRepository for SQLite.
type GraphExecutionRepository struct {
	db *DB
}

// NewGraphExecutionRepository creates a new SQLite graph execution repository.
func NewGraphExecutionRepository(db *DB) *GraphExecutionRepository {
	return &GraphExecutionRepository{db: db}
}

// Create creates a new graph execution.
func (r *GraphExecutionRepository) Create(ctx context.Context, exec *domain.GraphExecution) error {
	graphDefJSON, err := json.Marshal(exec.GraphDefinition)
	if err != nil {
		return fmt.Errorf("failed to marshal graph_definition: %w", err)
	}

	initialStateJSON, err := json.Marshal(exec.InitialState)
	if err != nil {
		return fmt.Errorf("failed to marshal initial_state: %w", err)
	}

	finalStateJSON, err := json.Marshal(exec.FinalState)
	if err != nil {
		return fmt.Errorf("failed to marshal final_state: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO graph_executions (id, trace_id, graph_name, graph_definition, thread_id, initial_state, final_state, started_at, ended_at, error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		exec.ID,
		exec.TraceID,
		exec.GraphName,
		string(graphDefJSON),
		exec.ThreadID,
		string(initialStateJSON),
		string(finalStateJSON),
		exec.StartedAt,
		exec.EndedAt,
		exec.Error,
	)
	if err != nil {
		return fmt.Errorf("failed to insert graph execution: %w", err)
	}

	return nil
}

// GetByID retrieves a graph execution by its ID.
func (r *GraphExecutionRepository) GetByID(ctx context.Context, id string) (*domain.GraphExecution, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, trace_id, graph_name, graph_definition, thread_id, initial_state, final_state, started_at, ended_at, error
		FROM graph_executions
		WHERE id = ?
	`, id)

	exec, err := r.scanGraphExecution(row)
	if err != nil {
		return nil, err
	}

	// Load node executions
	nodes, err := r.getNodeExecutions(ctx, id)
	if err != nil {
		return nil, err
	}
	exec.NodeExecutions = nodes

	// Load checkpoints
	checkpoints, err := r.GetCheckpoints(ctx, id)
	if err != nil {
		return nil, err
	}
	exec.Checkpoints = checkpoints

	return exec, nil
}

// GetByTraceID retrieves graph execution for a trace.
func (r *GraphExecutionRepository) GetByTraceID(ctx context.Context, traceID string) (*domain.GraphExecution, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, trace_id, graph_name, graph_definition, thread_id, initial_state, final_state, started_at, ended_at, error
		FROM graph_executions
		WHERE trace_id = ?
	`, traceID)

	exec, err := r.scanGraphExecution(row)
	if err != nil {
		return nil, err
	}

	// Load node executions
	nodes, err := r.getNodeExecutions(ctx, exec.ID)
	if err != nil {
		return nil, err
	}
	exec.NodeExecutions = nodes

	// Load checkpoints
	checkpoints, err := r.GetCheckpoints(ctx, exec.ID)
	if err != nil {
		return nil, err
	}
	exec.Checkpoints = checkpoints

	return exec, nil
}

// Update updates an existing graph execution.
func (r *GraphExecutionRepository) Update(ctx context.Context, exec *domain.GraphExecution) error {
	graphDefJSON, err := json.Marshal(exec.GraphDefinition)
	if err != nil {
		return fmt.Errorf("failed to marshal graph_definition: %w", err)
	}

	initialStateJSON, err := json.Marshal(exec.InitialState)
	if err != nil {
		return fmt.Errorf("failed to marshal initial_state: %w", err)
	}

	finalStateJSON, err := json.Marshal(exec.FinalState)
	if err != nil {
		return fmt.Errorf("failed to marshal final_state: %w", err)
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE graph_executions SET
			trace_id = ?, graph_name = ?, graph_definition = ?, thread_id = ?, initial_state = ?, final_state = ?, started_at = ?, ended_at = ?, error = ?
		WHERE id = ?
	`,
		exec.TraceID,
		exec.GraphName,
		string(graphDefJSON),
		exec.ThreadID,
		string(initialStateJSON),
		string(finalStateJSON),
		exec.StartedAt,
		exec.EndedAt,
		exec.Error,
		exec.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update graph execution: %w", err)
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

// Delete deletes a graph execution by its ID.
func (r *GraphExecutionRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM graph_executions WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete graph execution: %w", err)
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

// SaveCheckpoint saves a checkpoint.
func (r *GraphExecutionRepository) SaveCheckpoint(ctx context.Context, execID string, checkpoint *domain.Checkpoint) error {
	stateJSON, err := json.Marshal(checkpoint.State)
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	metadataJSON, err := json.Marshal(checkpoint.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO checkpoints (id, graph_execution_id, thread_id, step_number, state, metadata, parent_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		checkpoint.ID,
		execID,
		checkpoint.ThreadID,
		checkpoint.StepNumber,
		string(stateJSON),
		string(metadataJSON),
		checkpoint.ParentID,
		checkpoint.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert checkpoint: %w", err)
	}

	return nil
}

// GetCheckpoints retrieves all checkpoints for a graph execution.
func (r *GraphExecutionRepository) GetCheckpoints(ctx context.Context, execID string) ([]domain.Checkpoint, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, thread_id, step_number, state, metadata, parent_id, created_at
		FROM checkpoints
		WHERE graph_execution_id = ?
		ORDER BY step_number ASC
	`, execID)
	if err != nil {
		return nil, fmt.Errorf("failed to query checkpoints: %w", err)
	}
	defer rows.Close()

	var checkpoints []domain.Checkpoint
	for rows.Next() {
		var cp domain.Checkpoint
		var stateJSON, metadataJSON string
		var parentID sql.NullString

		err := rows.Scan(
			&cp.ID,
			&cp.ThreadID,
			&cp.StepNumber,
			&stateJSON,
			&metadataJSON,
			&parentID,
			&cp.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan checkpoint: %w", err)
		}

		if parentID.Valid {
			cp.ParentID = &parentID.String
		}

		if stateJSON != "" && stateJSON != "null" {
			if err := json.Unmarshal([]byte(stateJSON), &cp.State); err != nil {
				return nil, fmt.Errorf("failed to unmarshal state: %w", err)
			}
		}

		if metadataJSON != "" && metadataJSON != "null" {
			if err := json.Unmarshal([]byte(metadataJSON), &cp.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		checkpoints = append(checkpoints, cp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate checkpoints: %w", err)
	}

	return checkpoints, nil
}

// AddNodeExecution adds a node execution to a graph execution.
func (r *GraphExecutionRepository) AddNodeExecution(ctx context.Context, execID string, node *domain.NodeExecution) error {
	inputStateJSON, err := json.Marshal(node.InputState)
	if err != nil {
		return fmt.Errorf("failed to marshal input_state: %w", err)
	}

	outputStateJSON, err := json.Marshal(node.OutputState)
	if err != nil {
		return fmt.Errorf("failed to marshal output_state: %w", err)
	}

	stateDeltasJSON, err := json.Marshal(node.StateDeltas)
	if err != nil {
		return fmt.Errorf("failed to marshal state_deltas: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO node_executions (id, graph_execution_id, node_name, input_state, output_state, state_deltas, started_at, ended_at, error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		node.ID,
		execID,
		node.NodeName,
		string(inputStateJSON),
		string(outputStateJSON),
		string(stateDeltasJSON),
		node.StartedAt,
		node.EndedAt,
		node.Error,
	)
	if err != nil {
		return fmt.Errorf("failed to insert node execution: %w", err)
	}

	return nil
}

// getNodeExecutions retrieves all node executions for a graph execution.
func (r *GraphExecutionRepository) getNodeExecutions(ctx context.Context, execID string) ([]domain.NodeExecution, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, node_name, input_state, output_state, state_deltas, started_at, ended_at, error
		FROM node_executions
		WHERE graph_execution_id = ?
		ORDER BY started_at ASC
	`, execID)
	if err != nil {
		return nil, fmt.Errorf("failed to query node executions: %w", err)
	}
	defer rows.Close()

	var nodes []domain.NodeExecution
	for rows.Next() {
		var node domain.NodeExecution
		var inputStateJSON, outputStateJSON, stateDeltasJSON string
		var endedAt sql.NullTime
		var nodeError sql.NullString

		err := rows.Scan(
			&node.ID,
			&node.NodeName,
			&inputStateJSON,
			&outputStateJSON,
			&stateDeltasJSON,
			&node.StartedAt,
			&endedAt,
			&nodeError,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan node execution: %w", err)
		}

		if endedAt.Valid {
			node.EndedAt = &endedAt.Time
		}
		if nodeError.Valid {
			node.Error = &nodeError.String
		}

		if inputStateJSON != "" && inputStateJSON != "null" {
			if err := json.Unmarshal([]byte(inputStateJSON), &node.InputState); err != nil {
				return nil, fmt.Errorf("failed to unmarshal input_state: %w", err)
			}
		}

		if outputStateJSON != "" && outputStateJSON != "null" {
			if err := json.Unmarshal([]byte(outputStateJSON), &node.OutputState); err != nil {
				return nil, fmt.Errorf("failed to unmarshal output_state: %w", err)
			}
		}

		if stateDeltasJSON != "" && stateDeltasJSON != "null" {
			if err := json.Unmarshal([]byte(stateDeltasJSON), &node.StateDeltas); err != nil {
				return nil, fmt.Errorf("failed to unmarshal state_deltas: %w", err)
			}
		}

		nodes = append(nodes, node)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate node executions: %w", err)
	}

	return nodes, nil
}

// scanGraphExecution scans a single graph execution from a row.
func (r *GraphExecutionRepository) scanGraphExecution(row *sql.Row) (*domain.GraphExecution, error) {
	var exec domain.GraphExecution
	var graphDefJSON, initialStateJSON, finalStateJSON string
	var threadID sql.NullString
	var endedAt sql.NullTime
	var execError sql.NullString

	err := row.Scan(
		&exec.ID,
		&exec.TraceID,
		&exec.GraphName,
		&graphDefJSON,
		&threadID,
		&initialStateJSON,
		&finalStateJSON,
		&exec.StartedAt,
		&endedAt,
		&execError,
	)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan graph execution: %w", err)
	}

	if threadID.Valid {
		exec.ThreadID = threadID.String
	}
	if endedAt.Valid {
		exec.EndedAt = &endedAt.Time
	}
	if execError.Valid {
		exec.Error = &execError.String
	}

	if graphDefJSON != "" && graphDefJSON != "null" {
		if err := json.Unmarshal([]byte(graphDefJSON), &exec.GraphDefinition); err != nil {
			return nil, fmt.Errorf("failed to unmarshal graph_definition: %w", err)
		}
	}

	if initialStateJSON != "" && initialStateJSON != "null" {
		if err := json.Unmarshal([]byte(initialStateJSON), &exec.InitialState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal initial_state: %w", err)
		}
	}

	if finalStateJSON != "" && finalStateJSON != "null" {
		if err := json.Unmarshal([]byte(finalStateJSON), &exec.FinalState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal final_state: %w", err)
		}
	}

	return &exec, nil
}

// List retrieves graph executions matching the filter.
func (r *GraphExecutionRepository) List(ctx context.Context, filter repository.GraphExecutionFilter) ([]*domain.GraphExecution, error) {
	query := `
		SELECT g.id, g.trace_id, g.graph_name, g.graph_definition, g.thread_id, g.initial_state, g.final_state, g.started_at, g.ended_at, g.error
		FROM graph_executions g
	`
	args := []any{}
	conditions := []string{}

	// Join with traces for project filtering
	if filter.ProjectID != nil {
		query = `
			SELECT g.id, g.trace_id, g.graph_name, g.graph_definition, g.thread_id, g.initial_state, g.final_state, g.started_at, g.ended_at, g.error
			FROM graph_executions g
			INNER JOIN traces t ON g.trace_id = t.id
		`
		conditions = append(conditions, "t.project_id = ?")
		args = append(args, *filter.ProjectID)
	}

	if filter.TraceID != nil {
		conditions = append(conditions, "g.trace_id = ?")
		args = append(args, *filter.TraceID)
	}

	if filter.GraphName != nil {
		conditions = append(conditions, "g.graph_name LIKE ?")
		args = append(args, "%"+*filter.GraphName+"%")
	}

	if filter.HasError != nil {
		if *filter.HasError {
			conditions = append(conditions, "g.error IS NOT NULL")
		} else {
			conditions = append(conditions, "g.error IS NULL")
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}

	query += " ORDER BY g.started_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query graph executions: %w", err)
	}
	defer rows.Close()

	var executions []*domain.GraphExecution
	for rows.Next() {
		exec, err := r.scanGraphExecutionFromRows(rows)
		if err != nil {
			return nil, err
		}
		executions = append(executions, exec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate graph executions: %w", err)
	}

	return executions, nil
}

// Count returns the number of graph executions matching the filter.
func (r *GraphExecutionRepository) Count(ctx context.Context, filter repository.GraphExecutionFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM graph_executions g`
	args := []any{}
	conditions := []string{}

	// Join with traces for project filtering
	if filter.ProjectID != nil {
		query = `SELECT COUNT(*) FROM graph_executions g INNER JOIN traces t ON g.trace_id = t.id`
		conditions = append(conditions, "t.project_id = ?")
		args = append(args, *filter.ProjectID)
	}

	if filter.TraceID != nil {
		conditions = append(conditions, "g.trace_id = ?")
		args = append(args, *filter.TraceID)
	}

	if filter.GraphName != nil {
		conditions = append(conditions, "g.graph_name LIKE ?")
		args = append(args, "%"+*filter.GraphName+"%")
	}

	if filter.HasError != nil {
		if *filter.HasError {
			conditions = append(conditions, "g.error IS NOT NULL")
		} else {
			conditions = append(conditions, "g.error IS NULL")
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count graph executions: %w", err)
	}

	return count, nil
}

// scanGraphExecutionFromRows scans a graph execution from rows.
func (r *GraphExecutionRepository) scanGraphExecutionFromRows(rows *sql.Rows) (*domain.GraphExecution, error) {
	var exec domain.GraphExecution
	var graphDefJSON, initialStateJSON, finalStateJSON string
	var threadID sql.NullString
	var endedAt sql.NullTime
	var execError sql.NullString

	err := rows.Scan(
		&exec.ID,
		&exec.TraceID,
		&exec.GraphName,
		&graphDefJSON,
		&threadID,
		&initialStateJSON,
		&finalStateJSON,
		&exec.StartedAt,
		&endedAt,
		&execError,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan graph execution: %w", err)
	}

	if threadID.Valid {
		exec.ThreadID = threadID.String
	}
	if endedAt.Valid {
		exec.EndedAt = &endedAt.Time
	}
	if execError.Valid {
		exec.Error = &execError.String
	}

	if graphDefJSON != "" && graphDefJSON != "null" {
		if err := json.Unmarshal([]byte(graphDefJSON), &exec.GraphDefinition); err != nil {
			return nil, fmt.Errorf("failed to unmarshal graph_definition: %w", err)
		}
	}

	if initialStateJSON != "" && initialStateJSON != "null" {
		if err := json.Unmarshal([]byte(initialStateJSON), &exec.InitialState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal initial_state: %w", err)
		}
	}

	if finalStateJSON != "" && finalStateJSON != "null" {
		if err := json.Unmarshal([]byte(finalStateJSON), &exec.FinalState); err != nil {
			return nil, fmt.Errorf("failed to unmarshal final_state: %w", err)
		}
	}

	return &exec, nil
}

// Ensure GraphExecutionRepository implements repository.GraphExecutionRepository.
var _ repository.GraphExecutionRepository = (*GraphExecutionRepository)(nil)
