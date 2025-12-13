package domain_test

import (
	"testing"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/test/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProject_Validate(t *testing.T) {
	valid := domain.Project{
		ID:   testutil.NewUUID(),
		Name: "my-project",
	}

	tests := []struct {
		name    string
		modify  func(*domain.Project)
		wantErr error
	}{
		{
			name:    "valid project",
			modify:  func(p *domain.Project) {},
			wantErr: nil,
		},
		{
			name:    "missing ID",
			modify:  func(p *domain.Project) { p.ID = "" },
			wantErr: domain.ErrProjectIDRequired,
		},
		{
			name:    "missing name",
			modify:  func(p *domain.Project) { p.Name = "" },
			wantErr: domain.ErrProjectNameRequired,
		},
		{
			name: "with settings",
			modify: func(p *domain.Project) {
				p.Settings = map[string]any{"feature_flags": map[string]bool{"dark_mode": true}}
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			proj := valid
			tt.modify(&proj)

			err := proj.Validate()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestProject_AddAPIKey(t *testing.T) {
	proj := &domain.Project{
		ID:   testutil.NewUUID(),
		Name: "test-project",
	}

	key := domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "production-key",
		PublicKey: "pk_live_123",
		KeyType:   domain.APIKeyTypePublic,
	}

	proj.AddAPIKey(key)

	require.Len(t, proj.APIKeys, 1)
	assert.Equal(t, "production-key", proj.APIKeys[0].Name)
}

func TestProject_GetAPIKey(t *testing.T) {
	keyID := testutil.NewUUID()
	proj := &domain.Project{
		ID:   testutil.NewUUID(),
		Name: "test-project",
		APIKeys: []domain.APIKey{
			{ID: keyID, Name: "key-1"},
			{ID: testutil.NewUUID(), Name: "key-2"},
		},
	}

	t.Run("found", func(t *testing.T) {
		key := proj.GetAPIKey(keyID)
		require.NotNil(t, key)
		assert.Equal(t, "key-1", key.Name)
	})

	t.Run("not found", func(t *testing.T) {
		key := proj.GetAPIKey("nonexistent")
		assert.Nil(t, key)
	})
}

func TestProject_RemoveAPIKey(t *testing.T) {
	keyID := testutil.NewUUID()
	proj := &domain.Project{
		ID:   testutil.NewUUID(),
		Name: "test-project",
		APIKeys: []domain.APIKey{
			{ID: keyID, Name: "key-1"},
			{ID: testutil.NewUUID(), Name: "key-2"},
		},
	}

	removed := proj.RemoveAPIKey(keyID)

	assert.True(t, removed)
	assert.Len(t, proj.APIKeys, 1)
	assert.Equal(t, "key-2", proj.APIKeys[0].Name)
}

func TestAPIKeyType_IsValid(t *testing.T) {
	tests := []struct {
		name    string
		keyType domain.APIKeyType
		valid   bool
	}{
		{"public", domain.APIKeyTypePublic, true},
		{"secret", domain.APIKeyTypeSecret, true},
		{"invalid", domain.APIKeyType("INVALID"), false},
		{"empty", domain.APIKeyType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.keyType.IsValid())
		})
	}
}

func TestAPIKey_Validate(t *testing.T) {
	valid := domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "my-key",
		PublicKey: "pk_123",
		KeyType:   domain.APIKeyTypePublic,
	}

	tests := []struct {
		name    string
		modify  func(*domain.APIKey)
		wantErr bool
	}{
		{
			name:    "valid key",
			modify:  func(k *domain.APIKey) {},
			wantErr: false,
		},
		{
			name:    "missing ID",
			modify:  func(k *domain.APIKey) { k.ID = "" },
			wantErr: true,
		},
		{
			name:    "missing name",
			modify:  func(k *domain.APIKey) { k.Name = "" },
			wantErr: true,
		},
		{
			name:    "missing public key",
			modify:  func(k *domain.APIKey) { k.PublicKey = "" },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := valid
			tt.modify(&key)
			err := key.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAPIKey_IsActive(t *testing.T) {
	tests := []struct {
		name     string
		key      domain.APIKey
		expected bool
	}{
		{
			name:     "active key (nil RevokedAt)",
			key:      domain.APIKey{RevokedAt: nil},
			expected: true,
		},
		{
			name: "revoked key",
			key: domain.APIKey{
				RevokedAt: testutil.TimePtr(testutil.NowUTC()),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.key.IsActive())
		})
	}
}

func TestAPIKey_Revoke(t *testing.T) {
	key := domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "test-key",
		PublicKey: "pk_123",
	}

	key.Revoke()

	assert.NotNil(t, key.RevokedAt)
	assert.False(t, key.IsActive())
}

func TestNewProject(t *testing.T) {
	name := "my-awesome-project"

	proj := domain.NewProject(name)

	assert.NotEmpty(t, proj.ID)
	assert.Equal(t, name, proj.Name)
	assert.Empty(t, proj.APIKeys)
	assert.False(t, proj.CreatedAt.IsZero())
}

func TestNewAPIKey(t *testing.T) {
	name := "production"
	keyType := domain.APIKeyTypePublic

	key := domain.NewAPIKey(name, keyType)

	assert.NotEmpty(t, key.ID)
	assert.Equal(t, name, key.Name)
	assert.NotEmpty(t, key.PublicKey)
	assert.Equal(t, keyType, key.KeyType)
	assert.True(t, key.IsActive())
	assert.False(t, key.CreatedAt.IsZero())
}

func TestGeneratePublicKey(t *testing.T) {
	key := domain.GeneratePublicKey()

	assert.True(t, len(key) > 20)
	assert.Contains(t, key, "pk_")
}

func TestGenerateSecretKey(t *testing.T) {
	key := domain.GenerateSecretKey()

	assert.True(t, len(key) > 20)
	assert.Contains(t, key, "sk_")
}

func TestAPIKey_UpdateLastUsed(t *testing.T) {
	key := domain.APIKey{
		ID:        testutil.NewUUID(),
		Name:      "test-key",
		PublicKey: "pk_123",
		KeyType:   domain.APIKeyTypePublic,
	}

	// Initially nil
	assert.Nil(t, key.LastUsedAt)

	// Update last used
	key.UpdateLastUsed()

	// Now should be set
	require.NotNil(t, key.LastUsedAt)
	assert.False(t, key.LastUsedAt.IsZero())

	// Store first timestamp
	firstUsed := *key.LastUsedAt

	// Update again
	key.UpdateLastUsed()

	// Should be updated to a new time (or same time if fast)
	require.NotNil(t, key.LastUsedAt)
	assert.True(t, !key.LastUsedAt.Before(firstUsed))
}

func TestProject_GetActiveAPIKeys(t *testing.T) {
	t.Run("all active keys", func(t *testing.T) {
		proj := &domain.Project{
			ID:   testutil.NewUUID(),
			Name: "test-project",
			APIKeys: []domain.APIKey{
				{ID: testutil.NewUUID(), Name: "key-1"},
				{ID: testutil.NewUUID(), Name: "key-2"},
				{ID: testutil.NewUUID(), Name: "key-3"},
			},
		}

		active := proj.GetActiveAPIKeys()
		assert.Len(t, active, 3)
	})

	t.Run("mixed active and revoked keys", func(t *testing.T) {
		revokedTime := testutil.NowUTC()
		proj := &domain.Project{
			ID:   testutil.NewUUID(),
			Name: "test-project",
			APIKeys: []domain.APIKey{
				{ID: testutil.NewUUID(), Name: "active-1"},
				{ID: testutil.NewUUID(), Name: "revoked-1", RevokedAt: &revokedTime},
				{ID: testutil.NewUUID(), Name: "active-2"},
				{ID: testutil.NewUUID(), Name: "revoked-2", RevokedAt: &revokedTime},
			},
		}

		active := proj.GetActiveAPIKeys()
		assert.Len(t, active, 2)

		// Verify only active keys returned
		for _, key := range active {
			assert.True(t, key.IsActive())
			assert.Contains(t, key.Name, "active")
		}
	})

	t.Run("all revoked keys", func(t *testing.T) {
		revokedTime := testutil.NowUTC()
		proj := &domain.Project{
			ID:   testutil.NewUUID(),
			Name: "test-project",
			APIKeys: []domain.APIKey{
				{ID: testutil.NewUUID(), Name: "revoked-1", RevokedAt: &revokedTime},
				{ID: testutil.NewUUID(), Name: "revoked-2", RevokedAt: &revokedTime},
			},
		}

		active := proj.GetActiveAPIKeys()
		assert.Len(t, active, 0)
	})

	t.Run("no keys", func(t *testing.T) {
		proj := &domain.Project{
			ID:      testutil.NewUUID(),
			Name:    "test-project",
			APIKeys: []domain.APIKey{},
		}

		active := proj.GetActiveAPIKeys()
		assert.Len(t, active, 0)
	})
}
