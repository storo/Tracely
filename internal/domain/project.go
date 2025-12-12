package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// APIKeyType represents the type of API key.
type APIKeyType string

const (
	// APIKeyTypePublic is for public API keys (write operations).
	APIKeyTypePublic APIKeyType = "PUBLIC"
	// APIKeyTypeSecret is for secret API keys (read operations).
	APIKeyTypeSecret APIKeyType = "SECRET"
)

// validAPIKeyTypes contains all valid API key types.
var validAPIKeyTypes = map[APIKeyType]bool{
	APIKeyTypePublic: true,
	APIKeyTypeSecret: true,
}

// IsValid returns true if the key type is valid.
func (t APIKeyType) IsValid() bool {
	return validAPIKeyTypes[t]
}

// String returns the string representation of the key type.
func (t APIKeyType) String() string {
	return string(t)
}

// APIKey represents an API key for authenticating with the platform.
type APIKey struct {
	// ID is the unique identifier for the API key.
	ID string `json:"id"`

	// Name is a human-readable name for the key.
	Name string `json:"name"`

	// PublicKey is the public key value (e.g., "pk_live_xxx").
	PublicKey string `json:"public_key"`

	// SecretKeyHash is the hashed secret key (only for secret keys).
	SecretKeyHash *string `json:"secret_key_hash,omitempty"`

	// KeyType indicates whether this is a public or secret key.
	KeyType APIKeyType `json:"key_type"`

	// CreatedAt is when the key was created.
	CreatedAt time.Time `json:"created_at"`

	// LastUsedAt is when the key was last used.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`

	// RevokedAt is when the key was revoked (nil if active).
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// Validate checks if the API key has all required fields.
func (k *APIKey) Validate() error {
	if k.ID == "" {
		return fmt.Errorf("API key ID is required")
	}
	if k.Name == "" {
		return fmt.Errorf("API key name is required")
	}
	if k.PublicKey == "" {
		return fmt.Errorf("API key public key is required")
	}
	return nil
}

// IsActive returns true if the API key is active (not revoked).
func (k *APIKey) IsActive() bool {
	return k.RevokedAt == nil
}

// Revoke marks the API key as revoked.
func (k *APIKey) Revoke() {
	now := time.Now().UTC()
	k.RevokedAt = &now
}

// UpdateLastUsed updates the last used timestamp.
func (k *APIKey) UpdateLastUsed() {
	now := time.Now().UTC()
	k.LastUsedAt = &now
}

// Project represents a project/organization in the platform.
type Project struct {
	// ID is the unique identifier for the project.
	ID string `json:"id"`

	// Name is the human-readable name of the project.
	Name string `json:"name"`

	// Description is an optional description of the project.
	Description *string `json:"description,omitempty"`

	// APIKeys is the list of API keys for this project.
	APIKeys []APIKey `json:"api_keys,omitempty"`

	// Settings contains project-specific settings.
	Settings map[string]any `json:"settings,omitempty"`

	// CreatedAt is when the project was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when the project was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate checks if the project has all required fields.
func (p *Project) Validate() error {
	if p.ID == "" {
		return ErrProjectIDRequired
	}
	if p.Name == "" {
		return ErrProjectNameRequired
	}
	return nil
}

// AddAPIKey adds an API key to the project.
func (p *Project) AddAPIKey(key APIKey) {
	p.APIKeys = append(p.APIKeys, key)
}

// GetAPIKey returns the API key with the given ID, or nil if not found.
func (p *Project) GetAPIKey(id string) *APIKey {
	for i := range p.APIKeys {
		if p.APIKeys[i].ID == id {
			return &p.APIKeys[i]
		}
	}
	return nil
}

// RemoveAPIKey removes the API key with the given ID.
// Returns true if the key was found and removed.
func (p *Project) RemoveAPIKey(id string) bool {
	for i := range p.APIKeys {
		if p.APIKeys[i].ID == id {
			p.APIKeys = append(p.APIKeys[:i], p.APIKeys[i+1:]...)
			return true
		}
	}
	return false
}

// GetActiveAPIKeys returns only the active (non-revoked) API keys.
func (p *Project) GetActiveAPIKeys() []APIKey {
	var active []APIKey
	for _, key := range p.APIKeys {
		if key.IsActive() {
			active = append(active, key)
		}
	}
	return active
}

// NewProject creates a new Project with the given name.
func NewProject(name string) *Project {
	now := time.Now().UTC()
	return &Project{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewAPIKey creates a new API key with the given name and type.
func NewAPIKey(name string, keyType APIKeyType) *APIKey {
	var publicKey string
	if keyType == APIKeyTypePublic {
		publicKey = GeneratePublicKey()
	} else {
		publicKey = GenerateSecretKey()
	}

	return &APIKey{
		ID:        uuid.New().String(),
		Name:      name,
		PublicKey: publicKey,
		KeyType:   keyType,
		CreatedAt: time.Now().UTC(),
	}
}

// GeneratePublicKey generates a new public API key.
func GeneratePublicKey() string {
	return "pk_" + generateRandomKey(24)
}

// GenerateSecretKey generates a new secret API key.
func GenerateSecretKey() string {
	return "sk_" + generateRandomKey(32)
}

// generateRandomKey generates a random hex-encoded key of the given length.
func generateRandomKey(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to uuid if crypto/rand fails
		return uuid.New().String()
	}
	return hex.EncodeToString(bytes)
}
