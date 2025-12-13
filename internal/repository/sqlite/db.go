// Package sqlite provides SQLite implementations of repository interfaces.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// DB wraps a sql.DB with additional functionality.
type DB struct {
	*sql.DB
}

// Tx represents a database transaction.
type Tx interface {
	Exec(query string, args ...any) (sql.Result, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// NewDB creates a new SQLite database connection.
func NewDB(dsn string) (*DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Enable WAL mode for better concurrency (may fail for in-memory databases)
	_, _ = db.Exec("PRAGMA journal_mode = WAL")

	return &DB{DB: db}, nil
}

// Ping checks if the database connection is alive.
func (db *DB) Ping(ctx context.Context) error {
	return db.PingContext(ctx)
}

// Transaction executes a function within a database transaction.
func (db *DB) Transaction(ctx context.Context, fn func(tx Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("failed to rollback: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// RunMigrations runs all database migrations.
func (db *DB) RunMigrations() error {
	migrations := []string{
		migrationProjects,
		migrationTraces,
		migrationObservations,
		migrationScores,
		migrationGraphExecutions,
		migrationCheckpoints,
		migrationNodeExecutions,
		migrationAPIKeys,
		migrationIndexes,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("failed to run migration: %w", err)
		}
	}

	return nil
}

// Migrations
const migrationProjects = `
CREATE TABLE IF NOT EXISTS projects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    settings TEXT,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
`

const migrationTraces = `
CREATE TABLE IF NOT EXISTS traces (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    session_id TEXT,
    user_id TEXT,
    name TEXT NOT NULL,
    input TEXT,
    output TEXT,
    metadata TEXT,
    tags TEXT,
    status TEXT NOT NULL DEFAULT 'RUNNING',
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
`

const migrationObservations = `
CREATE TABLE IF NOT EXISTS observations (
    id TEXT PRIMARY KEY,
    trace_id TEXT NOT NULL,
    parent_id TEXT,
    type TEXT NOT NULL,
    name TEXT NOT NULL,
    level TEXT DEFAULT 'INFO',
    input TEXT,
    output TEXT,
    metadata TEXT,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    model TEXT,
    model_parameters TEXT,
    usage_input_tokens INTEGER,
    usage_output_tokens INTEGER,
    usage_total_cost REAL,
    completion_start_time DATETIME,
    graph_node TEXT,
    graph_state TEXT,
    checkpoint_id TEXT,
    thread_id TEXT,
    step_number INTEGER,
    FOREIGN KEY (trace_id) REFERENCES traces(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_id) REFERENCES observations(id) ON DELETE SET NULL
);
`

const migrationScores = `
CREATE TABLE IF NOT EXISTS scores (
    id TEXT PRIMARY KEY,
    trace_id TEXT,
    observation_id TEXT,
    name TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT 'API',
    comment TEXT,
    created_at DATETIME NOT NULL,
    FOREIGN KEY (trace_id) REFERENCES traces(id) ON DELETE CASCADE,
    FOREIGN KEY (observation_id) REFERENCES observations(id) ON DELETE CASCADE
);
`

const migrationGraphExecutions = `
CREATE TABLE IF NOT EXISTS graph_executions (
    id TEXT PRIMARY KEY,
    trace_id TEXT NOT NULL,
    graph_name TEXT NOT NULL,
    graph_definition TEXT,
    thread_id TEXT,
    initial_state TEXT,
    final_state TEXT,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    error TEXT,
    FOREIGN KEY (trace_id) REFERENCES traces(id) ON DELETE CASCADE
);
`

const migrationCheckpoints = `
CREATE TABLE IF NOT EXISTS checkpoints (
    id TEXT PRIMARY KEY,
    graph_execution_id TEXT NOT NULL,
    thread_id TEXT NOT NULL,
    step_number INTEGER NOT NULL,
    state TEXT NOT NULL,
    metadata TEXT,
    parent_id TEXT,
    created_at DATETIME NOT NULL,
    FOREIGN KEY (graph_execution_id) REFERENCES graph_executions(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_id) REFERENCES checkpoints(id) ON DELETE SET NULL
);
`

const migrationNodeExecutions = `
CREATE TABLE IF NOT EXISTS node_executions (
    id TEXT PRIMARY KEY,
    graph_execution_id TEXT NOT NULL,
    node_name TEXT NOT NULL,
    input_state TEXT,
    output_state TEXT,
    state_deltas TEXT,
    started_at DATETIME NOT NULL,
    ended_at DATETIME,
    error TEXT,
    FOREIGN KEY (graph_execution_id) REFERENCES graph_executions(id) ON DELETE CASCADE
);
`

const migrationAPIKeys = `
CREATE TABLE IF NOT EXISTS api_keys (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    name TEXT NOT NULL,
    public_key TEXT NOT NULL UNIQUE,
    secret_key_hash TEXT,
    key_type TEXT NOT NULL DEFAULT 'PUBLIC',
    created_at DATETIME NOT NULL,
    last_used_at DATETIME,
    revoked_at DATETIME,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);
`

const migrationIndexes = `
CREATE INDEX IF NOT EXISTS idx_traces_project_id ON traces(project_id);
CREATE INDEX IF NOT EXISTS idx_traces_session_id ON traces(session_id);
CREATE INDEX IF NOT EXISTS idx_traces_status ON traces(status);
CREATE INDEX IF NOT EXISTS idx_traces_started_at ON traces(started_at);
CREATE INDEX IF NOT EXISTS idx_observations_trace_id ON observations(trace_id);
CREATE INDEX IF NOT EXISTS idx_observations_parent_id ON observations(parent_id);
CREATE INDEX IF NOT EXISTS idx_observations_type ON observations(type);
CREATE INDEX IF NOT EXISTS idx_scores_trace_id ON scores(trace_id);
CREATE INDEX IF NOT EXISTS idx_scores_observation_id ON scores(observation_id);
CREATE INDEX IF NOT EXISTS idx_graph_executions_trace_id ON graph_executions(trace_id);
CREATE INDEX IF NOT EXISTS idx_checkpoints_graph_execution_id ON checkpoints(graph_execution_id);
CREATE INDEX IF NOT EXISTS idx_node_executions_graph_execution_id ON node_executions(graph_execution_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_project_id ON api_keys(project_id);
CREATE INDEX IF NOT EXISTS idx_api_keys_public_key ON api_keys(public_key);
`
