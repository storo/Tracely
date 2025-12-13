package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// ScoreRepository implements repository.ScoreRepository for SQLite.
type ScoreRepository struct {
	db *DB
}

// NewScoreRepository creates a new SQLite score repository.
func NewScoreRepository(db *DB) *ScoreRepository {
	return &ScoreRepository{db: db}
}

// Create creates a new score.
func (r *ScoreRepository) Create(ctx context.Context, score *domain.Score) error {
	valueJSON, err := json.Marshal(score.Value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO scores (id, trace_id, observation_id, name, value, value_type, source, comment, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		score.ID,
		score.TraceID,
		score.ObservationID,
		score.Name,
		string(valueJSON),
		string(score.ValueType),
		string(score.Source),
		score.Comment,
		score.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert score: %w", err)
	}

	return nil
}

// GetByID retrieves a score by its ID.
func (r *ScoreRepository) GetByID(ctx context.Context, id string) (*domain.Score, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, trace_id, observation_id, name, value, value_type, source, comment, created_at
		FROM scores
		WHERE id = ?
	`, id)

	return r.scanScore(row)
}

// List retrieves scores matching the filter.
func (r *ScoreRepository) List(ctx context.Context, filter repository.ScoreFilter) ([]*domain.Score, error) {
	query := "SELECT id, trace_id, observation_id, name, value, value_type, source, comment, created_at FROM scores WHERE 1=1"
	args := []any{}

	if filter.TraceID != nil {
		query += " AND trace_id = ?"
		args = append(args, *filter.TraceID)
	}

	if filter.ObservationID != nil {
		query += " AND observation_id = ?"
		args = append(args, *filter.ObservationID)
	}

	if filter.Name != nil {
		query += " AND name LIKE ?"
		args = append(args, "%"+*filter.Name+"%")
	}

	if filter.Source != nil {
		query += " AND source = ?"
		args = append(args, string(*filter.Source))
	}

	query += " ORDER BY created_at DESC"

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
		return nil, fmt.Errorf("failed to query scores: %w", err)
	}
	defer rows.Close()

	return r.scanScores(rows)
}

// Update updates an existing score.
func (r *ScoreRepository) Update(ctx context.Context, score *domain.Score) error {
	valueJSON, err := json.Marshal(score.Value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE scores SET
			trace_id = ?, observation_id = ?, name = ?, value = ?, value_type = ?, source = ?, comment = ?
		WHERE id = ?
	`,
		score.TraceID,
		score.ObservationID,
		score.Name,
		string(valueJSON),
		string(score.ValueType),
		string(score.Source),
		score.Comment,
		score.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update score: %w", err)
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

// Delete deletes a score by its ID.
func (r *ScoreRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM scores WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete score: %w", err)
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

// GetByTraceID retrieves all scores for a trace.
func (r *ScoreRepository) GetByTraceID(ctx context.Context, traceID string) ([]*domain.Score, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, trace_id, observation_id, name, value, value_type, source, comment, created_at
		FROM scores
		WHERE trace_id = ?
		ORDER BY created_at DESC
	`, traceID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scores: %w", err)
	}
	defer rows.Close()

	return r.scanScores(rows)
}

// GetByObservationID retrieves all scores for an observation.
func (r *ScoreRepository) GetByObservationID(ctx context.Context, observationID string) ([]*domain.Score, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, trace_id, observation_id, name, value, value_type, source, comment, created_at
		FROM scores
		WHERE observation_id = ?
		ORDER BY created_at DESC
	`, observationID)
	if err != nil {
		return nil, fmt.Errorf("failed to query scores: %w", err)
	}
	defer rows.Close()

	return r.scanScores(rows)
}

// scanScore scans a single score from a row.
func (r *ScoreRepository) scanScore(row *sql.Row) (*domain.Score, error) {
	var score domain.Score
	var traceID, observationID, comment sql.NullString
	var valueJSON, valueType, source string

	err := row.Scan(
		&score.ID,
		&traceID,
		&observationID,
		&score.Name,
		&valueJSON,
		&valueType,
		&source,
		&comment,
		&score.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan score: %w", err)
	}

	return r.populateScore(&score, traceID, observationID, comment, valueJSON, valueType, source)
}

// scanScores scans multiple scores from rows.
func (r *ScoreRepository) scanScores(rows *sql.Rows) ([]*domain.Score, error) {
	var scores []*domain.Score
	for rows.Next() {
		var score domain.Score
		var traceID, observationID, comment sql.NullString
		var valueJSON, valueType, source string

		err := rows.Scan(
			&score.ID,
			&traceID,
			&observationID,
			&score.Name,
			&valueJSON,
			&valueType,
			&source,
			&comment,
			&score.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan score: %w", err)
		}

		populated, err := r.populateScore(&score, traceID, observationID, comment, valueJSON, valueType, source)
		if err != nil {
			return nil, err
		}
		scores = append(scores, populated)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate scores: %w", err)
	}

	return scores, nil
}

// populateScore populates the score fields from scanned values.
func (r *ScoreRepository) populateScore(
	score *domain.Score,
	traceID, observationID, comment sql.NullString,
	valueJSON, valueType, source string,
) (*domain.Score, error) {
	if traceID.Valid {
		score.TraceID = &traceID.String
	}
	if observationID.Valid {
		score.ObservationID = &observationID.String
	}
	if comment.Valid {
		score.Comment = &comment.String
	}

	score.ValueType = domain.ScoreValueType(valueType)
	score.Source = domain.ScoreSource(source)

	// Unmarshal value based on value type
	if valueJSON != "" && valueJSON != "null" {
		switch score.ValueType {
		case domain.ScoreValueTypeNumeric:
			var v float64
			if err := json.Unmarshal([]byte(valueJSON), &v); err != nil {
				return nil, fmt.Errorf("failed to unmarshal numeric value: %w", err)
			}
			score.Value = v
		case domain.ScoreValueTypeBoolean:
			var v bool
			if err := json.Unmarshal([]byte(valueJSON), &v); err != nil {
				return nil, fmt.Errorf("failed to unmarshal boolean value: %w", err)
			}
			score.Value = v
		case domain.ScoreValueTypeCategorical:
			var v string
			if err := json.Unmarshal([]byte(valueJSON), &v); err != nil {
				return nil, fmt.Errorf("failed to unmarshal categorical value: %w", err)
			}
			score.Value = v
		default:
			// Fallback to any
			var v any
			if err := json.Unmarshal([]byte(valueJSON), &v); err != nil {
				return nil, fmt.Errorf("failed to unmarshal value: %w", err)
			}
			score.Value = v
		}
	}

	return score, nil
}

// Ensure ScoreRepository implements repository.ScoreRepository.
var _ repository.ScoreRepository = (*ScoreRepository)(nil)
