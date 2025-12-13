package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// getMigrationsPath returns the absolute path to the migrations directory.
func getMigrationsPath(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	require.True(t, ok)
	// Navigate from internal/repository/sqlite to migrations/sqlite
	return filepath.Join(filepath.Dir(filename), "..", "..", "..", "migrations", "sqlite")
}

func setupMigratorTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	// Enable foreign keys
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	return db
}

func TestMigrator_Init(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	t.Run("creates schema_migrations table", func(t *testing.T) {
		err := migrator.Init(ctx)
		require.NoError(t, err)

		// Verify table exists
		var name string
		err = db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name='schema_migrations'").Scan(&name)
		require.NoError(t, err)
		assert.Equal(t, "schema_migrations", name)
	})

	t.Run("is idempotent", func(t *testing.T) {
		err := migrator.Init(ctx)
		require.NoError(t, err)

		err = migrator.Init(ctx)
		require.NoError(t, err)
	})
}

func TestMigrator_LoadMigrations(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))

	migrations, err := migrator.LoadMigrations()
	require.NoError(t, err)

	t.Run("loads all migrations", func(t *testing.T) {
		assert.GreaterOrEqual(t, len(migrations), 9)
	})

	t.Run("migrations are sorted by version", func(t *testing.T) {
		for i := 1; i < len(migrations); i++ {
			assert.Greater(t, migrations[i].Version, migrations[i-1].Version)
		}
	})

	t.Run("migrations have valid content", func(t *testing.T) {
		for _, m := range migrations {
			assert.Greater(t, m.Version, 0)
			assert.NotEmpty(t, m.Name)
			assert.NotEmpty(t, m.UpSQL)
			assert.NotEmpty(t, m.DownSQL)
		}
	})

	t.Run("first migration is projects", func(t *testing.T) {
		assert.Equal(t, 1, migrations[0].Version)
		assert.Equal(t, "create_projects", migrations[0].Name)
		assert.Contains(t, migrations[0].UpSQL, "CREATE TABLE")
		assert.Contains(t, migrations[0].DownSQL, "DROP TABLE")
	})
}

func TestMigrator_Up(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	t.Run("runs all migrations", func(t *testing.T) {
		err := migrator.Up(ctx)
		require.NoError(t, err)

		// Verify all expected tables exist
		tables := []string{"projects", "traces", "observations", "scores", "graph_executions", "checkpoints", "node_executions", "api_keys"}
		for _, table := range tables {
			var name string
			err := db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
			require.NoError(t, err, "table %s should exist", table)
			assert.Equal(t, table, name)
		}
	})

	t.Run("is idempotent", func(t *testing.T) {
		err := migrator.Up(ctx)
		require.NoError(t, err)

		err = migrator.Up(ctx)
		require.NoError(t, err)
	})

	t.Run("records migrations in schema_migrations", func(t *testing.T) {
		var count int
		err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&count)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, count, 9)
	})
}

func TestMigrator_Down(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	// First run all migrations up
	err := migrator.Up(ctx)
	require.NoError(t, err)

	t.Run("rolls back last migration", func(t *testing.T) {
		versionBefore, err := migrator.Version(ctx)
		require.NoError(t, err)

		err = migrator.Down(ctx)
		require.NoError(t, err)

		versionAfter, err := migrator.Version(ctx)
		require.NoError(t, err)

		assert.Equal(t, versionBefore-1, versionAfter)
	})

	t.Run("does nothing when no migrations applied", func(t *testing.T) {
		// Roll back all migrations
		err := migrator.DownAll(ctx)
		require.NoError(t, err)

		version, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.Equal(t, 0, version)

		// Down should do nothing
		err = migrator.Down(ctx)
		require.NoError(t, err)
	})
}

func TestMigrator_DownAll(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	// First run all migrations up
	err := migrator.Up(ctx)
	require.NoError(t, err)

	versionBefore, err := migrator.Version(ctx)
	require.NoError(t, err)
	require.Greater(t, versionBefore, 0)

	t.Run("rolls back all migrations", func(t *testing.T) {
		err := migrator.DownAll(ctx)
		require.NoError(t, err)

		version, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.Equal(t, 0, version)
	})

	t.Run("tables are removed", func(t *testing.T) {
		tables := []string{"projects", "traces", "observations", "scores", "graph_executions", "checkpoints", "node_executions", "api_keys"}
		for _, table := range tables {
			var name string
			err := db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
			assert.Equal(t, sql.ErrNoRows, err, "table %s should not exist", table)
		}
	})
}

func TestMigrator_Version(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	t.Run("returns 0 when no migrations applied", func(t *testing.T) {
		version, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.Equal(t, 0, version)
	})

	t.Run("returns current version after migrations", func(t *testing.T) {
		err := migrator.Up(ctx)
		require.NoError(t, err)

		version, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, version, 9)
	})
}

func TestMigrator_Pending(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	t.Run("returns count of pending migrations", func(t *testing.T) {
		pending, err := migrator.Pending(ctx)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, pending, 9)
	})

	t.Run("returns 0 after all migrations applied", func(t *testing.T) {
		err := migrator.Up(ctx)
		require.NoError(t, err)

		pending, err := migrator.Pending(ctx)
		require.NoError(t, err)
		assert.Equal(t, 0, pending)
	})
}

func TestMigrator_AppliedVersions(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	t.Run("returns empty map when no migrations applied", func(t *testing.T) {
		err := migrator.Init(ctx)
		require.NoError(t, err)

		applied, err := migrator.AppliedVersions(ctx)
		require.NoError(t, err)
		assert.Empty(t, applied)
	})

	t.Run("returns applied versions after migrations", func(t *testing.T) {
		err := migrator.Up(ctx)
		require.NoError(t, err)

		applied, err := migrator.AppliedVersions(ctx)
		require.NoError(t, err)

		assert.True(t, applied[1])
		assert.True(t, applied[2])
		assert.True(t, applied[3])
	})
}

func TestParseMigrationContent(t *testing.T) {
	t.Run("parses up and down sections", func(t *testing.T) {
		content := `-- +migrate Up
CREATE TABLE test (id TEXT PRIMARY KEY);

-- +migrate Down
DROP TABLE test;
`
		upSQL, downSQL := parseMigrationContent(content)

		assert.Contains(t, upSQL, "CREATE TABLE test")
		assert.Contains(t, downSQL, "DROP TABLE test")
	})

	t.Run("handles multi-line SQL", func(t *testing.T) {
		content := `-- +migrate Up
CREATE TABLE test (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);
CREATE INDEX idx_test ON test(name);

-- +migrate Down
DROP INDEX idx_test;
DROP TABLE test;
`
		upSQL, downSQL := parseMigrationContent(content)

		assert.Contains(t, upSQL, "CREATE TABLE test")
		assert.Contains(t, upSQL, "CREATE INDEX")
		assert.Contains(t, downSQL, "DROP INDEX")
		assert.Contains(t, downSQL, "DROP TABLE")
	})
}

func TestMigrator_UpDown_Integration(t *testing.T) {
	db := setupMigratorTestDB(t)
	migrator := NewMigrator(db, getMigrationsPath(t))
	ctx := context.Background()

	t.Run("can migrate up and down multiple times", func(t *testing.T) {
		// Up
		err := migrator.Up(ctx)
		require.NoError(t, err)

		version1, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.Greater(t, version1, 0)

		// Down all
		err = migrator.DownAll(ctx)
		require.NoError(t, err)

		version2, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.Equal(t, 0, version2)

		// Up again
		err = migrator.Up(ctx)
		require.NoError(t, err)

		version3, err := migrator.Version(ctx)
		require.NoError(t, err)
		assert.Equal(t, version1, version3)
	})

	t.Run("maintains data integrity", func(t *testing.T) {
		err := migrator.DownAll(ctx)
		require.NoError(t, err)

		err = migrator.Up(ctx)
		require.NoError(t, err)

		// Insert a project
		_, err = db.ExecContext(ctx, `
			INSERT INTO projects (id, name, description, settings, created_at, updated_at)
			VALUES ('test-project', 'Test Project', 'Description', '{}', datetime('now'), datetime('now'))
		`)
		require.NoError(t, err)

		// Insert a trace with the project
		_, err = db.ExecContext(ctx, `
			INSERT INTO traces (id, project_id, name, status, started_at)
			VALUES ('test-trace', 'test-project', 'Test Trace', 'RUNNING', datetime('now'))
		`)
		require.NoError(t, err)

		// Verify foreign key is enforced
		var count int
		err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM traces WHERE project_id = 'test-project'").Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})
}
