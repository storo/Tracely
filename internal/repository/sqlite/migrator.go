package sqlite

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Migration represents a single database migration.
type Migration struct {
	Version int
	Name    string
	UpSQL   string
	DownSQL string
}

// Migrator handles database migrations.
type Migrator struct {
	db             *sql.DB
	migrationsPath string
}

// NewMigrator creates a new Migrator instance with the given migrations path.
func NewMigrator(db *sql.DB, migrationsPath string) *Migrator {
	return &Migrator{
		db:             db,
		migrationsPath: migrationsPath,
	}
}

// Init creates the schema_migrations table if it doesn't exist.
func (m *Migrator) Init(ctx context.Context) error {
	_, err := m.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at DATETIME NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}
	return nil
}

// Up runs all pending migrations.
func (m *Migrator) Up(ctx context.Context) error {
	if err := m.Init(ctx); err != nil {
		return err
	}

	migrations, err := m.LoadMigrations()
	if err != nil {
		return err
	}

	applied, err := m.AppliedVersions(ctx)
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		if applied[migration.Version] {
			continue
		}

		if err := m.runMigration(ctx, migration, true); err != nil {
			return fmt.Errorf("failed to apply migration %d (%s): %w", migration.Version, migration.Name, err)
		}
	}

	return nil
}

// Down rolls back the last migration.
func (m *Migrator) Down(ctx context.Context) error {
	if err := m.Init(ctx); err != nil {
		return err
	}

	version, err := m.Version(ctx)
	if err != nil {
		return err
	}

	if version == 0 {
		return nil // No migrations to roll back
	}

	migrations, err := m.LoadMigrations()
	if err != nil {
		return err
	}

	for _, migration := range migrations {
		if migration.Version == version {
			if err := m.runMigration(ctx, migration, false); err != nil {
				return fmt.Errorf("failed to rollback migration %d (%s): %w", migration.Version, migration.Name, err)
			}
			return nil
		}
	}

	return fmt.Errorf("migration %d not found", version)
}

// DownAll rolls back all migrations.
func (m *Migrator) DownAll(ctx context.Context) error {
	for {
		version, err := m.Version(ctx)
		if err != nil {
			return err
		}
		if version == 0 {
			return nil
		}
		if err := m.Down(ctx); err != nil {
			return err
		}
	}
}

// Version returns the current migration version.
func (m *Migrator) Version(ctx context.Context) (int, error) {
	if err := m.Init(ctx); err != nil {
		return 0, err
	}

	var version sql.NullInt64
	err := m.db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get current version: %w", err)
	}

	if !version.Valid {
		return 0, nil
	}

	return int(version.Int64), nil
}

// AppliedVersions returns a map of applied migration versions.
func (m *Migrator) AppliedVersions(ctx context.Context) (map[int]bool, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to query applied versions: %w", err)
	}
	defer rows.Close()

	applied := make(map[int]bool)
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("failed to scan version: %w", err)
		}
		applied[version] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate versions: %w", err)
	}

	return applied, nil
}

// LoadMigrations loads all migrations from the migrations directory.
func (m *Migrator) LoadMigrations() ([]Migration, error) {
	entries, err := os.ReadDir(m.migrationsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var migrations []Migration
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		migration, err := m.parseMigrationFile(entry.Name())
		if err != nil {
			return nil, err
		}

		migrations = append(migrations, migration)
	}

	// Sort by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

// parseMigrationFile parses a migration file and returns a Migration.
func (m *Migrator) parseMigrationFile(filename string) (Migration, error) {
	// Extract version and name from filename (e.g., "001_create_projects.sql")
	parts := strings.SplitN(strings.TrimSuffix(filename, ".sql"), "_", 2)
	if len(parts) != 2 {
		return Migration{}, fmt.Errorf("invalid migration filename: %s", filename)
	}

	version, err := strconv.Atoi(parts[0])
	if err != nil {
		return Migration{}, fmt.Errorf("invalid version in filename %s: %w", filename, err)
	}

	content, err := os.ReadFile(filepath.Join(m.migrationsPath, filename))
	if err != nil {
		return Migration{}, fmt.Errorf("failed to read migration file %s: %w", filename, err)
	}

	upSQL, downSQL := parseMigrationContent(string(content))

	return Migration{
		Version: version,
		Name:    parts[1],
		UpSQL:   upSQL,
		DownSQL: downSQL,
	}, nil
}

// parseMigrationContent parses migration content into up and down SQL.
func parseMigrationContent(content string) (upSQL, downSQL string) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var current *strings.Builder
	var upBuilder, downBuilder strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "-- +migrate Up") {
			current = &upBuilder
			continue
		} else if strings.HasPrefix(trimmed, "-- +migrate Down") {
			current = &downBuilder
			continue
		}

		if current != nil {
			current.WriteString(line)
			current.WriteString("\n")
		}
	}

	return strings.TrimSpace(upBuilder.String()), strings.TrimSpace(downBuilder.String())
}

// runMigration runs a single migration (up or down).
func (m *Migrator) runMigration(ctx context.Context, migration Migration, up bool) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var sqlToRun string
	if up {
		sqlToRun = migration.UpSQL
	} else {
		sqlToRun = migration.DownSQL
	}

	// Execute migration SQL
	if _, err := tx.ExecContext(ctx, sqlToRun); err != nil {
		return fmt.Errorf("failed to execute SQL: %w", err)
	}

	// Update schema_migrations table
	if up {
		_, err = tx.ExecContext(ctx,
			"INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)",
			migration.Version, migration.Name, time.Now().UTC())
	} else {
		_, err = tx.ExecContext(ctx,
			"DELETE FROM schema_migrations WHERE version = ?",
			migration.Version)
	}
	if err != nil {
		return fmt.Errorf("failed to update schema_migrations: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Pending returns the number of pending migrations.
func (m *Migrator) Pending(ctx context.Context) (int, error) {
	if err := m.Init(ctx); err != nil {
		return 0, err
	}

	migrations, err := m.LoadMigrations()
	if err != nil {
		return 0, err
	}

	applied, err := m.AppliedVersions(ctx)
	if err != nil {
		return 0, err
	}

	pending := 0
	for _, migration := range migrations {
		if !applied[migration.Version] {
			pending++
		}
	}

	return pending, nil
}
