package sqlite_test

import (
	"context"
	"testing"

	"github.com/storo/tracely/internal/repository/sqlite"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDB_InMemory(t *testing.T) {
	db, err := sqlite.NewDB(":memory:")
	require.NoError(t, err)
	defer db.Close()

	assert.NotNil(t, db)
}

func TestDB_Ping(t *testing.T) {
	db, err := sqlite.NewDB(":memory:")
	require.NoError(t, err)
	defer db.Close()

	err = db.Ping(context.Background())
	assert.NoError(t, err)
}

func TestDB_RunMigrations(t *testing.T) {
	db, err := sqlite.NewDB(testutil.UniqueMemoryDSN())
	require.NoError(t, err)
	defer db.Close()

	err = db.RunMigrations()
	require.NoError(t, err)

	// Verify tables exist
	tables := []string{"projects", "traces", "observations", "scores", "graph_executions", "checkpoints", "node_executions", "api_keys"}
	for _, table := range tables {
		t.Run(table, func(t *testing.T) {
			var count int
			err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
			require.NoError(t, err)
			assert.Equal(t, 1, count, "table %s should exist", table)
		})
	}
}

func TestDB_RunMigrations_Idempotent(t *testing.T) {
	db, err := sqlite.NewDB(testutil.UniqueMemoryDSN())
	require.NoError(t, err)
	defer db.Close()

	// Run migrations twice
	err = db.RunMigrations()
	require.NoError(t, err)

	err = db.RunMigrations()
	require.NoError(t, err)
}

func TestDB_Transaction(t *testing.T) {
	db, err := sqlite.NewDB(testutil.UniqueMemoryDSN())
	require.NoError(t, err)
	defer db.Close()

	err = db.RunMigrations()
	require.NoError(t, err)

	// Test successful transaction
	err = db.Transaction(context.Background(), func(tx sqlite.Tx) error {
		_, err := tx.Exec("INSERT INTO projects (id, name, created_at, updated_at) VALUES (?, ?, datetime('now'), datetime('now'))", "test-id", "test-project")
		return err
	})
	require.NoError(t, err)

	// Verify data was committed
	var name string
	err = db.QueryRow("SELECT name FROM projects WHERE id = ?", "test-id").Scan(&name)
	require.NoError(t, err)
	assert.Equal(t, "test-project", name)
}

func TestDB_Transaction_Rollback(t *testing.T) {
	db, err := sqlite.NewDB(testutil.UniqueMemoryDSN())
	require.NoError(t, err)
	defer db.Close()

	err = db.RunMigrations()
	require.NoError(t, err)

	// Test failed transaction (should rollback)
	err = db.Transaction(context.Background(), func(tx sqlite.Tx) error {
		_, err := tx.Exec("INSERT INTO projects (id, name, created_at, updated_at) VALUES (?, ?, datetime('now'), datetime('now'))", "rollback-id", "rollback-project")
		if err != nil {
			return err
		}
		return assert.AnError // Force rollback
	})
	require.Error(t, err)

	// Verify data was NOT committed
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM projects WHERE id = ?", "rollback-id").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestDB_Close(t *testing.T) {
	db, err := sqlite.NewDB(":memory:")
	require.NoError(t, err)

	err = db.Close()
	assert.NoError(t, err)

	// Ping should fail after close
	err = db.Ping(context.Background())
	assert.Error(t, err)
}
