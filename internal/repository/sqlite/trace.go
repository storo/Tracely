package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// TraceRepository implements repository.TraceRepository for SQLite.
type TraceRepository struct {
	db *DB
}

// NewTraceRepository creates a new SQLite trace repository.
func NewTraceRepository(db *DB) *TraceRepository {
	return &TraceRepository{db: db}
}

// Create creates a new trace.
func (r *TraceRepository) Create(ctx context.Context, trace *domain.Trace) error {
	inputJSON, err := json.Marshal(trace.Input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	outputJSON, err := json.Marshal(trace.Output)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	metadataJSON, err := json.Marshal(trace.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	tagsJSON, err := json.Marshal(trace.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO traces (id, project_id, session_id, user_id, name, input, output, metadata, tags, status, started_at, ended_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		trace.ID,
		trace.ProjectID,
		trace.SessionID,
		trace.UserID,
		trace.Name,
		string(inputJSON),
		string(outputJSON),
		string(metadataJSON),
		string(tagsJSON),
		string(trace.Status),
		trace.StartedAt,
		trace.EndedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert trace: %w", err)
	}

	return nil
}

// GetByID retrieves a trace by its ID.
func (r *TraceRepository) GetByID(ctx context.Context, id string) (*domain.Trace, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, session_id, user_id, name, input, output, metadata, tags, status, started_at, ended_at
		FROM traces
		WHERE id = ?
	`, id)

	return r.scanTrace(row)
}

// List retrieves traces matching the filter.
func (r *TraceRepository) List(ctx context.Context, filter repository.TraceFilter) ([]*domain.Trace, error) {
	query := "SELECT id, project_id, session_id, user_id, name, input, output, metadata, tags, status, started_at, ended_at FROM traces WHERE 1=1"
	args := []any{}

	if filter.ProjectID != nil {
		query += " AND project_id = ?"
		args = append(args, *filter.ProjectID)
	}

	if filter.SessionID != nil {
		query += " AND session_id = ?"
		args = append(args, *filter.SessionID)
	}

	if filter.UserID != nil {
		query += " AND user_id = ?"
		args = append(args, *filter.UserID)
	}

	if filter.Status != nil {
		query += " AND status = ?"
		args = append(args, string(*filter.Status))
	}

	if filter.Name != nil {
		query += " AND name LIKE ?"
		args = append(args, "%"+*filter.Name+"%")
	}

	if filter.StartedAfter != nil {
		query += " AND started_at >= ?"
		args = append(args, *filter.StartedAfter)
	}

	if filter.StartedBefore != nil {
		query += " AND started_at <= ?"
		args = append(args, *filter.StartedBefore)
	}

	// Order by started_at descending (newest first)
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
		return nil, fmt.Errorf("failed to query traces: %w", err)
	}
	defer rows.Close()

	var traces []*domain.Trace
	for rows.Next() {
		trace, err := r.scanTraceFromRows(rows)
		if err != nil {
			return nil, err
		}
		traces = append(traces, trace)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate traces: %w", err)
	}

	return traces, nil
}

// Update updates an existing trace.
func (r *TraceRepository) Update(ctx context.Context, trace *domain.Trace) error {
	inputJSON, err := json.Marshal(trace.Input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	outputJSON, err := json.Marshal(trace.Output)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %w", err)
	}

	metadataJSON, err := json.Marshal(trace.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	tagsJSON, err := json.Marshal(trace.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE traces
		SET project_id = ?, session_id = ?, user_id = ?, name = ?, input = ?, output = ?, metadata = ?, tags = ?, status = ?, started_at = ?, ended_at = ?
		WHERE id = ?
	`,
		trace.ProjectID,
		trace.SessionID,
		trace.UserID,
		trace.Name,
		string(inputJSON),
		string(outputJSON),
		string(metadataJSON),
		string(tagsJSON),
		string(trace.Status),
		trace.StartedAt,
		trace.EndedAt,
		trace.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update trace: %w", err)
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

// Delete deletes a trace by its ID.
func (r *TraceRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM traces WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete trace: %w", err)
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

// BatchCreate creates multiple traces in a single operation.
func (r *TraceRepository) BatchCreate(ctx context.Context, traces []*domain.Trace) error {
	if len(traces) == 0 {
		return nil
	}

	return r.db.Transaction(ctx, func(tx Tx) error {
		for _, trace := range traces {
			inputJSON, err := json.Marshal(trace.Input)
			if err != nil {
				return fmt.Errorf("failed to marshal input: %w", err)
			}

			outputJSON, err := json.Marshal(trace.Output)
			if err != nil {
				return fmt.Errorf("failed to marshal output: %w", err)
			}

			metadataJSON, err := json.Marshal(trace.Metadata)
			if err != nil {
				return fmt.Errorf("failed to marshal metadata: %w", err)
			}

			tagsJSON, err := json.Marshal(trace.Tags)
			if err != nil {
				return fmt.Errorf("failed to marshal tags: %w", err)
			}

			_, err = tx.ExecContext(ctx, `
				INSERT INTO traces (id, project_id, session_id, user_id, name, input, output, metadata, tags, status, started_at, ended_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`,
				trace.ID,
				trace.ProjectID,
				trace.SessionID,
				trace.UserID,
				trace.Name,
				string(inputJSON),
				string(outputJSON),
				string(metadataJSON),
				string(tagsJSON),
				string(trace.Status),
				trace.StartedAt,
				trace.EndedAt,
			)
			if err != nil {
				return fmt.Errorf("failed to insert trace: %w", err)
			}
		}
		return nil
	})
}

// Count returns the number of traces matching the filter.
func (r *TraceRepository) Count(ctx context.Context, filter repository.TraceFilter) (int64, error) {
	query := "SELECT COUNT(*) FROM traces WHERE 1=1"
	args := []any{}

	if filter.ProjectID != nil {
		query += " AND project_id = ?"
		args = append(args, *filter.ProjectID)
	}

	if filter.SessionID != nil {
		query += " AND session_id = ?"
		args = append(args, *filter.SessionID)
	}

	if filter.UserID != nil {
		query += " AND user_id = ?"
		args = append(args, *filter.UserID)
	}

	if filter.Status != nil {
		query += " AND status = ?"
		args = append(args, string(*filter.Status))
	}

	if filter.Name != nil {
		query += " AND name LIKE ?"
		args = append(args, "%"+*filter.Name+"%")
	}

	if filter.StartedAfter != nil {
		query += " AND started_at >= ?"
		args = append(args, *filter.StartedAfter)
	}

	if filter.StartedBefore != nil {
		query += " AND started_at <= ?"
		args = append(args, *filter.StartedBefore)
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count traces: %w", err)
	}

	return count, nil
}

// scanTrace scans a single trace from a row.
func (r *TraceRepository) scanTrace(row *sql.Row) (*domain.Trace, error) {
	var trace domain.Trace
	var sessionID, userID sql.NullString
	var inputJSON, outputJSON, metadataJSON, tagsJSON string
	var status string
	var endedAt sql.NullTime

	err := row.Scan(
		&trace.ID,
		&trace.ProjectID,
		&sessionID,
		&userID,
		&trace.Name,
		&inputJSON,
		&outputJSON,
		&metadataJSON,
		&tagsJSON,
		&status,
		&trace.StartedAt,
		&endedAt,
	)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan trace: %w", err)
	}

	return r.populateTrace(&trace, sessionID, userID, inputJSON, outputJSON, metadataJSON, tagsJSON, status, endedAt)
}

// scanTraceFromRows scans a single trace from rows.
func (r *TraceRepository) scanTraceFromRows(rows *sql.Rows) (*domain.Trace, error) {
	var trace domain.Trace
	var sessionID, userID sql.NullString
	var inputJSON, outputJSON, metadataJSON, tagsJSON string
	var status string
	var endedAt sql.NullTime

	err := rows.Scan(
		&trace.ID,
		&trace.ProjectID,
		&sessionID,
		&userID,
		&trace.Name,
		&inputJSON,
		&outputJSON,
		&metadataJSON,
		&tagsJSON,
		&status,
		&trace.StartedAt,
		&endedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan trace: %w", err)
	}

	return r.populateTrace(&trace, sessionID, userID, inputJSON, outputJSON, metadataJSON, tagsJSON, status, endedAt)
}

// populateTrace populates the trace fields from scanned values.
func (r *TraceRepository) populateTrace(
	trace *domain.Trace,
	sessionID, userID sql.NullString,
	inputJSON, outputJSON, metadataJSON, tagsJSON string,
	status string,
	endedAt sql.NullTime,
) (*domain.Trace, error) {
	if sessionID.Valid {
		trace.SessionID = &sessionID.String
	}
	if userID.Valid {
		trace.UserID = &userID.String
	}

	trace.Status = domain.TraceStatus(status)

	if endedAt.Valid {
		trace.EndedAt = &endedAt.Time
	}

	// Unmarshal JSON fields
	if inputJSON != "" && inputJSON != "null" {
		if err := json.Unmarshal([]byte(inputJSON), &trace.Input); err != nil {
			return nil, fmt.Errorf("failed to unmarshal input: %w", err)
		}
	}

	if outputJSON != "" && outputJSON != "null" {
		if err := json.Unmarshal([]byte(outputJSON), &trace.Output); err != nil {
			return nil, fmt.Errorf("failed to unmarshal output: %w", err)
		}
	}

	if metadataJSON != "" && metadataJSON != "null" {
		if err := json.Unmarshal([]byte(metadataJSON), &trace.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	if tagsJSON != "" && tagsJSON != "null" {
		if err := json.Unmarshal([]byte(tagsJSON), &trace.Tags); err != nil {
			return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
		}
	}

	return trace, nil
}

// CountByStatus returns the number of traces with a specific status for a project.
func (r *TraceRepository) CountByStatus(ctx context.Context, projectID string, status domain.TraceStatus) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM traces WHERE project_id = ? AND status = ?",
		projectID, string(status),
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count traces by status: %w", err)
	}
	return count, nil
}

// AverageDuration returns the average duration in milliseconds for completed traces in a project.
func (r *TraceRepository) AverageDuration(ctx context.Context, projectID string) (float64, error) {
	var avgDuration sql.NullFloat64
	err := r.db.QueryRowContext(ctx, `
		SELECT AVG((julianday(ended_at) - julianday(started_at)) * 86400000)
		FROM traces
		WHERE project_id = ? AND ended_at IS NOT NULL
	`, projectID).Scan(&avgDuration)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate average duration: %w", err)
	}
	if !avgDuration.Valid {
		return 0, nil
	}
	return avgDuration.Float64, nil
}

// Ensure TraceRepository implements repository.TraceRepository.
var _ repository.TraceRepository = (*TraceRepository)(nil)
