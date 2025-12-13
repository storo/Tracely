package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
)

// ProjectRepository implements repository.ProjectRepository for SQLite.
type ProjectRepository struct {
	db *DB
}

// NewProjectRepository creates a new SQLite project repository.
func NewProjectRepository(db *DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// Create creates a new project.
func (r *ProjectRepository) Create(ctx context.Context, project *domain.Project) error {
	settingsJSON, err := json.Marshal(project.Settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO projects (id, name, description, settings, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		project.ID,
		project.Name,
		project.Description,
		string(settingsJSON),
		project.CreatedAt,
		project.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return repository.ErrDuplicateKey
		}
		return fmt.Errorf("failed to insert project: %w", err)
	}

	return nil
}

// GetByID retrieves a project by its ID.
func (r *ProjectRepository) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, settings, created_at, updated_at
		FROM projects
		WHERE id = ?
	`, id)

	project, err := r.scanProject(row)
	if err != nil {
		return nil, err
	}

	// Load API keys
	keys, err := r.getAPIKeys(ctx, id)
	if err != nil {
		return nil, err
	}
	project.APIKeys = keys

	return project, nil
}

// GetByName retrieves a project by its name.
func (r *ProjectRepository) GetByName(ctx context.Context, name string) (*domain.Project, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, settings, created_at, updated_at
		FROM projects
		WHERE name = ?
	`, name)

	project, err := r.scanProject(row)
	if err != nil {
		return nil, err
	}

	// Load API keys
	keys, err := r.getAPIKeys(ctx, project.ID)
	if err != nil {
		return nil, err
	}
	project.APIKeys = keys

	return project, nil
}

// List retrieves projects matching the filter.
func (r *ProjectRepository) List(ctx context.Context, filter repository.ProjectFilter) ([]*domain.Project, error) {
	query := "SELECT id, name, description, settings, created_at, updated_at FROM projects WHERE 1=1"
	args := []any{}

	if filter.Name != nil {
		query += " AND name LIKE ?"
		args = append(args, "%"+*filter.Name+"%")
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
		return nil, fmt.Errorf("failed to query projects: %w", err)
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		project, err := r.scanProjectFromRows(rows)
		if err != nil {
			return nil, err
		}

		// Load API keys for each project
		keys, err := r.getAPIKeys(ctx, project.ID)
		if err != nil {
			return nil, err
		}
		project.APIKeys = keys

		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate projects: %w", err)
	}

	return projects, nil
}

// Count returns the number of projects matching the filter.
func (r *ProjectRepository) Count(ctx context.Context, filter repository.ProjectFilter) (int64, error) {
	query := "SELECT COUNT(*) FROM projects WHERE 1=1"
	args := []any{}

	if filter.Name != nil {
		query += " AND name LIKE ?"
		args = append(args, "%"+*filter.Name+"%")
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count projects: %w", err)
	}

	return count, nil
}

// Update updates an existing project.
func (r *ProjectRepository) Update(ctx context.Context, project *domain.Project) error {
	settingsJSON, err := json.Marshal(project.Settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE projects SET
			name = ?, description = ?, settings = ?, updated_at = ?
		WHERE id = ?
	`,
		project.Name,
		project.Description,
		string(settingsJSON),
		project.UpdatedAt,
		project.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return repository.ErrDuplicateKey
		}
		return fmt.Errorf("failed to update project: %w", err)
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

// Delete deletes a project by its ID.
func (r *ProjectRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM projects WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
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

// GetByAPIKey retrieves a project by API key.
func (r *ProjectRepository) GetByAPIKey(ctx context.Context, apiKey string) (*domain.Project, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT p.id, p.name, p.description, p.settings, p.created_at, p.updated_at
		FROM projects p
		INNER JOIN api_keys k ON k.project_id = p.id
		WHERE k.public_key = ? AND k.revoked_at IS NULL
	`, apiKey)

	project, err := r.scanProject(row)
	if err != nil {
		return nil, err
	}

	// Load API keys
	keys, err := r.getAPIKeys(ctx, project.ID)
	if err != nil {
		return nil, err
	}
	project.APIKeys = keys

	return project, nil
}

// AddAPIKey adds an API key to a project.
func (r *ProjectRepository) AddAPIKey(ctx context.Context, projectID string, key *domain.APIKey) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO api_keys (id, project_id, name, public_key, secret_key_hash, key_type, created_at, last_used_at, revoked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		key.ID,
		projectID,
		key.Name,
		key.PublicKey,
		key.SecretKeyHash,
		string(key.KeyType),
		key.CreatedAt,
		key.LastUsedAt,
		key.RevokedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return repository.ErrDuplicateKey
		}
		return fmt.Errorf("failed to insert API key: %w", err)
	}

	return nil
}

// RevokeAPIKey revokes an API key.
func (r *ProjectRepository) RevokeAPIKey(ctx context.Context, projectID, keyID string) error {
	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx, `
		UPDATE api_keys SET revoked_at = ?
		WHERE id = ? AND project_id = ?
	`, now, keyID, projectID)
	if err != nil {
		return fmt.Errorf("failed to revoke API key: %w", err)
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

// getAPIKeys retrieves all API keys for a project.
func (r *ProjectRepository) getAPIKeys(ctx context.Context, projectID string) ([]domain.APIKey, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, public_key, secret_key_hash, key_type, created_at, last_used_at, revoked_at
		FROM api_keys
		WHERE project_id = ?
		ORDER BY created_at DESC
	`, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query API keys: %w", err)
	}
	defer rows.Close()

	var keys []domain.APIKey
	for rows.Next() {
		var key domain.APIKey
		var secretKeyHash sql.NullString
		var keyType string
		var lastUsedAt, revokedAt sql.NullTime

		err := rows.Scan(
			&key.ID,
			&key.Name,
			&key.PublicKey,
			&secretKeyHash,
			&keyType,
			&key.CreatedAt,
			&lastUsedAt,
			&revokedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan API key: %w", err)
		}

		if secretKeyHash.Valid {
			key.SecretKeyHash = &secretKeyHash.String
		}
		key.KeyType = domain.APIKeyType(keyType)
		if lastUsedAt.Valid {
			key.LastUsedAt = &lastUsedAt.Time
		}
		if revokedAt.Valid {
			key.RevokedAt = &revokedAt.Time
		}

		keys = append(keys, key)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate API keys: %w", err)
	}

	return keys, nil
}

// scanProject scans a single project from a row.
func (r *ProjectRepository) scanProject(row *sql.Row) (*domain.Project, error) {
	var project domain.Project
	var description sql.NullString
	var settingsJSON string

	err := row.Scan(
		&project.ID,
		&project.Name,
		&description,
		&settingsJSON,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan project: %w", err)
	}

	if description.Valid {
		project.Description = &description.String
	}

	if settingsJSON != "" && settingsJSON != "null" {
		if err := json.Unmarshal([]byte(settingsJSON), &project.Settings); err != nil {
			return nil, fmt.Errorf("failed to unmarshal settings: %w", err)
		}
	}

	return &project, nil
}

// scanProjectFromRows scans a single project from rows.
func (r *ProjectRepository) scanProjectFromRows(rows *sql.Rows) (*domain.Project, error) {
	var project domain.Project
	var description sql.NullString
	var settingsJSON string

	err := rows.Scan(
		&project.ID,
		&project.Name,
		&description,
		&settingsJSON,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to scan project: %w", err)
	}

	if description.Valid {
		project.Description = &description.String
	}

	if settingsJSON != "" && settingsJSON != "null" {
		if err := json.Unmarshal([]byte(settingsJSON), &project.Settings); err != nil {
			return nil, fmt.Errorf("failed to unmarshal settings: %w", err)
		}
	}

	return &project, nil
}

// Ensure ProjectRepository implements repository.ProjectRepository.
var _ repository.ProjectRepository = (*ProjectRepository)(nil)
