package config_test

import (
	"testing"
	"time"

	"github.com/storo/tracely/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Defaults(t *testing.T) {
	cfg := config.New()

	// Server defaults
	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 30*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.Server.WriteTimeout)

	// Database defaults
	assert.Equal(t, "sqlite", cfg.Database.Driver)
	assert.Equal(t, "./data/tracely.db", cfg.Database.SQLitePath)

	// Ingestion defaults
	assert.Equal(t, 100, cfg.Ingestion.BatchSize)
	assert.Equal(t, 5*time.Second, cfg.Ingestion.BatchTimeout)
	assert.Equal(t, 4, cfg.Ingestion.Workers)
	assert.True(t, cfg.Ingestion.AsyncEnabled)
}

func TestServerConfig_Address(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		port     int
		expected string
	}{
		{"default", "0.0.0.0", 8080, "0.0.0.0:8080"},
		{"localhost", "127.0.0.1", 8080, "127.0.0.1:8080"},
		{"custom port", "0.0.0.0", 9000, "0.0.0.0:9000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.ServerConfig{Host: tt.host, Port: tt.port}
			assert.Equal(t, tt.expected, cfg.Address())
		})
	}
}

func TestDatabaseConfig_DSN(t *testing.T) {
	tests := []struct {
		name     string
		cfg      config.DatabaseConfig
		expected string
	}{
		{
			name: "sqlite",
			cfg: config.DatabaseConfig{
				Driver:     "sqlite",
				SQLitePath: "./data/test.db",
			},
			expected: "./data/test.db",
		},
		{
			name: "postgres",
			cfg: config.DatabaseConfig{
				Driver:   "postgres",
				Host:     "localhost",
				Port:     5432,
				Database: "tracely",
				Username: "user",
				Password: "pass",
				SSLMode:  "disable",
			},
			expected: "postgres://user:pass@localhost:5432/tracely?sslmode=disable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.cfg.DSN())
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*config.Config)
		wantErr bool
	}{
		{
			name:    "valid default config",
			modify:  func(c *config.Config) {},
			wantErr: false,
		},
		{
			name:    "invalid port zero",
			modify:  func(c *config.Config) { c.Server.Port = 0 },
			wantErr: true,
		},
		{
			name:    "invalid port too high",
			modify:  func(c *config.Config) { c.Server.Port = 70000 },
			wantErr: true,
		},
		{
			name:    "invalid database driver",
			modify:  func(c *config.Config) { c.Database.Driver = "invalid" },
			wantErr: true,
		},
		{
			name:    "sqlite without path",
			modify:  func(c *config.Config) { c.Database.SQLitePath = "" },
			wantErr: true,
		},
		{
			name: "postgres without host",
			modify: func(c *config.Config) {
				c.Database.Driver = "postgres"
				c.Database.Host = ""
			},
			wantErr: true,
		},
		{
			name:    "invalid batch size",
			modify:  func(c *config.Config) { c.Ingestion.BatchSize = 0 },
			wantErr: true,
		},
		{
			name:    "invalid workers",
			modify:  func(c *config.Config) { c.Ingestion.Workers = 0 },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.New()
			tt.modify(cfg)

			err := cfg.Validate()

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfig_IsSQLite(t *testing.T) {
	cfg := config.New()
	assert.True(t, cfg.Database.IsSQLite())

	cfg.Database.Driver = "postgres"
	assert.False(t, cfg.Database.IsSQLite())
}

func TestConfig_IsPostgres(t *testing.T) {
	cfg := config.New()
	assert.False(t, cfg.Database.IsPostgres())

	cfg.Database.Driver = "postgres"
	assert.True(t, cfg.Database.IsPostgres())
}

func TestLogConfig_Defaults(t *testing.T) {
	cfg := config.New()

	assert.Equal(t, "info", cfg.Log.Level)
	assert.Equal(t, "json", cfg.Log.Format)
}

func TestFeaturesConfig_Defaults(t *testing.T) {
	cfg := config.New()

	assert.True(t, cfg.Features.LangGraphSupport)
	assert.True(t, cfg.Features.GraphVisualization)
	assert.True(t, cfg.Features.PromptManagement)
}

func TestConfig_Clone(t *testing.T) {
	original := config.New()
	original.Server.Port = 9999

	clone := original.Clone()

	// Modify clone
	clone.Server.Port = 1111

	// Original should be unchanged
	assert.Equal(t, 9999, original.Server.Port)
	assert.Equal(t, 1111, clone.Server.Port)
}

func TestDatabaseConfig_PostgresDSN_WithoutPassword(t *testing.T) {
	cfg := config.DatabaseConfig{
		Driver:   "postgres",
		Host:     "localhost",
		Port:     5432,
		Database: "tracely",
		Username: "user",
		Password: "",
		SSLMode:  "disable",
	}

	dsn := cfg.DSN()
	assert.Equal(t, "postgres://user@localhost:5432/tracely?sslmode=disable", dsn)
}

func TestNewWithOptions(t *testing.T) {
	cfg := config.New(
		config.WithServerPort(8080),
		config.WithDatabaseDriver("postgres"),
		config.WithLogLevel("debug"),
	)

	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, "postgres", cfg.Database.Driver)
	assert.Equal(t, "debug", cfg.Log.Level)
}

func TestValidDrivers(t *testing.T) {
	validDrivers := []string{"sqlite", "postgres"}

	for _, driver := range validDrivers {
		t.Run(driver, func(t *testing.T) {
			cfg := config.New()
			cfg.Database.Driver = driver
			if driver == "postgres" {
				cfg.Database.Host = "localhost"
				cfg.Database.Port = 5432
				cfg.Database.Database = "test"
			}
			err := cfg.Validate()
			require.NoError(t, err)
		})
	}
}
