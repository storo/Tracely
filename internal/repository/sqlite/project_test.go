package sqlite_test

import (
	"context"
	"testing"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository"
	"github.com/storo/tracely/internal/repository/sqlite"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupProjectTestDB(t *testing.T) (*sqlite.DB, *sqlite.ProjectRepository) {
	t.Helper()
	db, err := sqlite.NewDB(testutil.UniqueMemoryDSN())
	require.NoError(t, err)

	err = db.RunMigrations()
	require.NoError(t, err)

	repo := sqlite.NewProjectRepository(db)

	t.Cleanup(func() { db.Close() })

	return db, repo
}

func TestProjectRepository_Create(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "test-project",
		Settings:  map[string]any{"retention_days": 30},
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Verify persisted
	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	assert.Equal(t, project.Name, found.Name)
	assert.Equal(t, float64(30), found.Settings["retention_days"])
}

func TestProjectRepository_Create_WithDescription(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	description := "A test project description"
	project := &domain.Project{
		ID:          testutil.NewUUID(),
		Name:        "project-with-desc",
		Description: &description,
		CreatedAt:   testutil.NowUTC(),
		UpdatedAt:   testutil.NowUTC(),
	}

	err := repo.Create(ctx, project)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	require.NotNil(t, found.Description)
	assert.Equal(t, description, *found.Description)
}

func TestProjectRepository_Create_DuplicateName(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project1 := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "duplicate-name",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project1)
	require.NoError(t, err)

	project2 := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "duplicate-name",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err = repo.Create(ctx, project2)
	assert.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrDuplicateKey)
}

func TestProjectRepository_GetByID_NotFound(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_GetByName(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "unique-project-name",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	found, err := repo.GetByName(ctx, "unique-project-name")
	require.NoError(t, err)
	assert.Equal(t, project.ID, found.ID)
}

func TestProjectRepository_GetByName_NotFound(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByName(ctx, "nonexistent-name")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_Update(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "original-name",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Update
	newDesc := "Updated description"
	project.Name = "updated-name"
	project.Description = &newDesc
	project.Settings = map[string]any{"feature_x": true}
	project.UpdatedAt = testutil.NowUTC()

	err = repo.Update(ctx, project)
	require.NoError(t, err)

	// Verify
	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	assert.Equal(t, "updated-name", found.Name)
	require.NotNil(t, found.Description)
	assert.Equal(t, newDesc, *found.Description)
	assert.Equal(t, true, found.Settings["feature_x"])
}

func TestProjectRepository_Delete(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "to-delete",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	err = repo.Delete(ctx, project.ID)
	require.NoError(t, err)

	_, err = repo.GetByID(ctx, project.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_List_NoFilter(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	// Create multiple projects
	for i := 0; i < 3; i++ {
		project := &domain.Project{
			ID:        testutil.NewUUID(),
			Name:      "project-" + string(rune('a'+i)),
			CreatedAt: testutil.NowUTC(),
			UpdatedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, project)
		require.NoError(t, err)
	}

	projects, err := repo.List(ctx, repository.ProjectFilter{})
	require.NoError(t, err)
	assert.Len(t, projects, 3)
}

func TestProjectRepository_List_WithNameFilter(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project1 := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "production-app",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	project2 := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "staging-app",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}

	err := repo.Create(ctx, project1)
	require.NoError(t, err)
	err = repo.Create(ctx, project2)
	require.NoError(t, err)

	// Filter by name
	name := "production"
	projects, err := repo.List(ctx, repository.ProjectFilter{Name: &name})
	require.NoError(t, err)
	assert.Len(t, projects, 1)
	assert.Equal(t, "production-app", projects[0].Name)
}

func TestProjectRepository_List_WithPagination(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	// Create 5 projects
	for i := 0; i < 5; i++ {
		project := &domain.Project{
			ID:        testutil.NewUUID(),
			Name:      "project-" + string(rune('a'+i)),
			CreatedAt: testutil.NowUTC(),
			UpdatedAt: testutil.NowUTC(),
		}
		err := repo.Create(ctx, project)
		require.NoError(t, err)
	}

	// Get first page
	projects, err := repo.List(ctx, repository.ProjectFilter{Limit: 2, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, projects, 2)

	// Get second page
	projects, err = repo.List(ctx, repository.ProjectFilter{Limit: 2, Offset: 2})
	require.NoError(t, err)
	assert.Len(t, projects, 2)

	// Get last page
	projects, err = repo.List(ctx, repository.ProjectFilter{Limit: 2, Offset: 4})
	require.NoError(t, err)
	assert.Len(t, projects, 1)
}

func TestProjectRepository_AddAPIKey(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-with-keys",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Add API key
	key := &domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "test-key",
		PublicKey: "pk_test_" + testutil.NewUUID()[:8],
		KeyType:   domain.APIKeyTypePublic,
		CreatedAt: testutil.NowUTC(),
	}

	err = repo.AddAPIKey(ctx, project.ID, key)
	require.NoError(t, err)

	// Verify key was added
	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	require.Len(t, found.APIKeys, 1)
	assert.Equal(t, key.Name, found.APIKeys[0].Name)
	assert.Equal(t, key.PublicKey, found.APIKeys[0].PublicKey)
	assert.Equal(t, domain.APIKeyTypePublic, found.APIKeys[0].KeyType)
}

func TestProjectRepository_AddAPIKey_SecretKey(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-with-secret",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Add secret API key
	secretHash := "hashed_secret_value"
	key := &domain.APIKey{
		ID:            testutil.NewUUID(),
		Name:          "secret-key",
		PublicKey:     "sk_test_" + testutil.NewUUID()[:8],
		SecretKeyHash: &secretHash,
		KeyType:       domain.APIKeyTypeSecret,
		CreatedAt:     testutil.NowUTC(),
	}

	err = repo.AddAPIKey(ctx, project.ID, key)
	require.NoError(t, err)

	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	require.Len(t, found.APIKeys, 1)
	assert.Equal(t, domain.APIKeyTypeSecret, found.APIKeys[0].KeyType)
	require.NotNil(t, found.APIKeys[0].SecretKeyHash)
	assert.Equal(t, secretHash, *found.APIKeys[0].SecretKeyHash)
}

func TestProjectRepository_GetByAPIKey(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-lookup",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Add API key
	publicKey := "pk_lookup_" + testutil.NewUUID()[:8]
	key := &domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "lookup-key",
		PublicKey: publicKey,
		KeyType:   domain.APIKeyTypePublic,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.AddAPIKey(ctx, project.ID, key)
	require.NoError(t, err)

	// Lookup by API key
	found, err := repo.GetByAPIKey(ctx, publicKey)
	require.NoError(t, err)
	assert.Equal(t, project.ID, found.ID)
	assert.Equal(t, project.Name, found.Name)
}

func TestProjectRepository_GetByAPIKey_NotFound(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	_, err := repo.GetByAPIKey(ctx, "pk_nonexistent")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_GetByAPIKey_RevokedKey(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-revoked",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Add and revoke API key
	publicKey := "pk_revoked_" + testutil.NewUUID()[:8]
	key := &domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "revoked-key",
		PublicKey: publicKey,
		KeyType:   domain.APIKeyTypePublic,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.AddAPIKey(ctx, project.ID, key)
	require.NoError(t, err)

	err = repo.RevokeAPIKey(ctx, project.ID, key.ID)
	require.NoError(t, err)

	// Lookup by revoked API key should fail
	_, err = repo.GetByAPIKey(ctx, publicKey)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_RevokeAPIKey(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-revoke",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Add API key
	key := &domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "to-revoke",
		PublicKey: "pk_revoke_" + testutil.NewUUID()[:8],
		KeyType:   domain.APIKeyTypePublic,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.AddAPIKey(ctx, project.ID, key)
	require.NoError(t, err)

	// Revoke
	err = repo.RevokeAPIKey(ctx, project.ID, key.ID)
	require.NoError(t, err)

	// Verify key is revoked
	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	require.Len(t, found.APIKeys, 1)
	require.NotNil(t, found.APIKeys[0].RevokedAt)
}

func TestProjectRepository_RevokeAPIKey_NotFound(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-no-key",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	err = repo.RevokeAPIKey(ctx, project.ID, "nonexistent-key")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_MultipleAPIKeys(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-multi-keys",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	// Add multiple keys
	for i := 0; i < 3; i++ {
		key := &domain.APIKey{
			ID:        testutil.NewUUID(),
			Name:      "key-" + string(rune('a'+i)),
			PublicKey: "pk_multi_" + testutil.NewUUID()[:8],
			KeyType:   domain.APIKeyTypePublic,
			CreatedAt: testutil.NowUTC(),
		}
		err = repo.AddAPIKey(ctx, project.ID, key)
		require.NoError(t, err)
	}

	found, err := repo.GetByID(ctx, project.ID)
	require.NoError(t, err)
	assert.Len(t, found.APIKeys, 3)
}

func TestProjectRepository_Update_NotFound(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        "nonexistent-id",
		Name:      "test",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}

	err := repo.Update(ctx, project)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_Update_DuplicateName(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	// Create two projects
	project1 := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-one",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	project2 := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-two",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project1)
	require.NoError(t, err)
	err = repo.Create(ctx, project2)
	require.NoError(t, err)

	// Try to update project2 to have the same name as project1
	project2.Name = "project-one"
	err = repo.Update(ctx, project2)
	assert.ErrorIs(t, err, repository.ErrDuplicateKey)
}

func TestProjectRepository_Delete_NotFound(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "nonexistent-id")
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestProjectRepository_AddAPIKey_DuplicateKey(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	project := &domain.Project{
		ID:        testutil.NewUUID(),
		Name:      "project-dup-key",
		CreatedAt: testutil.NowUTC(),
		UpdatedAt: testutil.NowUTC(),
	}
	err := repo.Create(ctx, project)
	require.NoError(t, err)

	publicKey := "pk_duplicate_" + testutil.NewUUID()[:8]

	// Add first key
	key1 := &domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "key-1",
		PublicKey: publicKey,
		KeyType:   domain.APIKeyTypePublic,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.AddAPIKey(ctx, project.ID, key1)
	require.NoError(t, err)

	// Try to add second key with same public key
	key2 := &domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "key-2",
		PublicKey: publicKey, // Same public key
		KeyType:   domain.APIKeyTypePublic,
		CreatedAt: testutil.NowUTC(),
	}
	err = repo.AddAPIKey(ctx, project.ID, key2)
	assert.ErrorIs(t, err, repository.ErrDuplicateKey)
}

func TestProjectRepository_Count(t *testing.T) {
	_, repo := setupProjectTestDB(t)
	ctx := context.Background()

	t.Run("returns 0 for empty database", func(t *testing.T) {
		count, err := repo.Count(ctx, repository.ProjectFilter{})
		require.NoError(t, err)
		assert.Equal(t, int64(0), count)
	})

	t.Run("counts all projects", func(t *testing.T) {
		// Create 3 projects
		for i := 0; i < 3; i++ {
			project := &domain.Project{
				ID:        testutil.NewUUID(),
				Name:      "project-" + string(rune('a'+i)),
				CreatedAt: testutil.NowUTC(),
				UpdatedAt: testutil.NowUTC(),
			}
			err := repo.Create(ctx, project)
			require.NoError(t, err)
		}

		count, err := repo.Count(ctx, repository.ProjectFilter{})
		require.NoError(t, err)
		assert.Equal(t, int64(3), count)
	})

	t.Run("counts with name filter", func(t *testing.T) {
		// Create projects with specific names
		for _, name := range []string{"test-alpha", "test-beta", "prod-gamma"} {
			project := &domain.Project{
				ID:        testutil.NewUUID(),
				Name:      name,
				CreatedAt: testutil.NowUTC(),
				UpdatedAt: testutil.NowUTC(),
			}
			err := repo.Create(ctx, project)
			require.NoError(t, err)
		}

		// Filter by "test" should match 2
		nameFilter := "test"
		count, err := repo.Count(ctx, repository.ProjectFilter{Name: &nameFilter})
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})
}
