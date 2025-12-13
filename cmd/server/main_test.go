package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/storo/tracely/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewApplication_Success(t *testing.T) {
	// Use temp directory for SQLite database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18080 // Use valid test port

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	require.NotNil(t, app)

	// Verify all components are initialized
	assert.NotNil(t, app.Server)
	assert.NotNil(t, app.DB)
	assert.NotNil(t, app.Router)
	assert.NotNil(t, app.Config)

	// Cleanup
	err = app.Close()
	assert.NoError(t, err)
}

func TestNewApplication_InvalidConfig(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: -1, // Invalid port
		},
		Database: config.DatabaseConfig{
			Driver: "invalid",
		},
	}

	app, err := NewApplication(cfg)
	assert.Error(t, err)
	assert.Nil(t, app)
	assert.Contains(t, err.Error(), "invalid configuration")
}

func TestNewApplication_InvalidDBPath(t *testing.T) {
	cfg := config.New()
	// Use an invalid path that can't be created (requires root)
	cfg.Database.SQLitePath = "/root/nonexistent/restricted/test.db"

	app, err := NewApplication(cfg)
	// On most systems this will fail due to permissions
	if err != nil {
		assert.Nil(t, app)
		assert.Contains(t, err.Error(), "failed to create data directory")
	} else if app != nil {
		app.Close()
	}
}

func TestNewApplication_WithSubdirectory(t *testing.T) {
	tmpDir := t.TempDir()
	// Create a path with nested directories
	dbPath := filepath.Join(tmpDir, "nested", "dirs", "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18081

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	require.NotNil(t, app)

	// Verify directory was created
	dir := filepath.Dir(dbPath)
	_, err = os.Stat(dir)
	assert.NoError(t, err)

	app.Close()
}

func TestNewApplication_InMemoryDB(t *testing.T) {
	cfg := config.New()
	cfg.Database.SQLitePath = ":memory:"
	cfg.Server.Port = 18082

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	require.NotNil(t, app)

	app.Close()
}

func TestSetupLogger_LogLevels(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		expected zerolog.Level
	}{
		{
			name:     "debug level",
			level:    "debug",
			expected: zerolog.DebugLevel,
		},
		{
			name:     "info level",
			level:    "info",
			expected: zerolog.InfoLevel,
		},
		{
			name:     "warn level",
			level:    "warn",
			expected: zerolog.WarnLevel,
		},
		{
			name:     "error level",
			level:    "error",
			expected: zerolog.ErrorLevel,
		},
		{
			name:     "unknown level defaults to info",
			level:    "unknown",
			expected: zerolog.InfoLevel,
		},
		{
			name:     "empty level defaults to info",
			level:    "",
			expected: zerolog.InfoLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.LogConfig{
				Level:  tt.level,
				Format: "json",
			}

			_ = SetupLogger(cfg)

			assert.Equal(t, tt.expected, zerolog.GlobalLevel())
		})
	}
}

func TestSetupLogger_Formats(t *testing.T) {
	tests := []struct {
		name   string
		format string
	}{
		{
			name:   "json format",
			format: "json",
		},
		{
			name:   "console format",
			format: "console",
		},
		{
			name:   "text format",
			format: "text",
		},
		{
			name:   "empty format defaults to json",
			format: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.LogConfig{
				Level:  "info",
				Format: tt.format,
			}

			logger := SetupLogger(cfg)

			// Just verify logger was created without panic
			assert.NotNil(t, logger)
		})
	}
}

func TestLoadEnvConfig(t *testing.T) {
	// Save original env values
	origHost := os.Getenv("TRACELY_HOST")
	origPort := os.Getenv("TRACELY_PORT")
	origDBPath := os.Getenv("TRACELY_SQLITE_PATH")
	origLogLevel := os.Getenv("TRACELY_LOG_LEVEL")
	origLogFormat := os.Getenv("TRACELY_LOG_FORMAT")

	// Cleanup after test
	t.Cleanup(func() {
		restoreEnv("TRACELY_HOST", origHost)
		restoreEnv("TRACELY_PORT", origPort)
		restoreEnv("TRACELY_SQLITE_PATH", origDBPath)
		restoreEnv("TRACELY_LOG_LEVEL", origLogLevel)
		restoreEnv("TRACELY_LOG_FORMAT", origLogFormat)
	})

	t.Run("loads all env variables", func(t *testing.T) {
		os.Setenv("TRACELY_HOST", "192.168.1.1")
		os.Setenv("TRACELY_PORT", "9000")
		os.Setenv("TRACELY_SQLITE_PATH", "/custom/path.db")
		os.Setenv("TRACELY_LOG_LEVEL", "debug")
		os.Setenv("TRACELY_LOG_FORMAT", "console")

		cfg := config.New()
		LoadEnvConfig(cfg)

		assert.Equal(t, "192.168.1.1", cfg.Server.Host)
		assert.Equal(t, 9000, cfg.Server.Port)
		assert.Equal(t, "/custom/path.db", cfg.Database.SQLitePath)
		assert.Equal(t, "debug", cfg.Log.Level)
		assert.Equal(t, "console", cfg.Log.Format)
	})

	t.Run("ignores empty env variables", func(t *testing.T) {
		os.Unsetenv("TRACELY_HOST")
		os.Unsetenv("TRACELY_PORT")
		os.Unsetenv("TRACELY_SQLITE_PATH")
		os.Unsetenv("TRACELY_LOG_LEVEL")
		os.Unsetenv("TRACELY_LOG_FORMAT")

		cfg := config.New()
		originalHost := cfg.Server.Host
		originalPort := cfg.Server.Port

		LoadEnvConfig(cfg)

		assert.Equal(t, originalHost, cfg.Server.Host)
		assert.Equal(t, originalPort, cfg.Server.Port)
	})

	t.Run("handles invalid port gracefully", func(t *testing.T) {
		os.Setenv("TRACELY_PORT", "not-a-number")

		cfg := config.New()
		originalPort := cfg.Server.Port

		LoadEnvConfig(cfg)

		// Port should remain unchanged since parsing failed
		assert.Equal(t, originalPort, cfg.Server.Port)
	})
}

func TestLoadEnvConfig_IndividualVars(t *testing.T) {
	tests := []struct {
		name      string
		envKey    string
		envValue  string
		checkFunc func(t *testing.T, cfg *config.Config)
	}{
		{
			name:     "host only",
			envKey:   "TRACELY_HOST",
			envValue: "10.0.0.1",
			checkFunc: func(t *testing.T, cfg *config.Config) {
				assert.Equal(t, "10.0.0.1", cfg.Server.Host)
			},
		},
		{
			name:     "sqlite path only",
			envKey:   "TRACELY_SQLITE_PATH",
			envValue: "/data/tracely.db",
			checkFunc: func(t *testing.T, cfg *config.Config) {
				assert.Equal(t, "/data/tracely.db", cfg.Database.SQLitePath)
			},
		},
		{
			name:     "log level only",
			envKey:   "TRACELY_LOG_LEVEL",
			envValue: "error",
			checkFunc: func(t *testing.T, cfg *config.Config) {
				assert.Equal(t, "error", cfg.Log.Level)
			},
		},
		{
			name:     "log format only",
			envKey:   "TRACELY_LOG_FORMAT",
			envValue: "text",
			checkFunc: func(t *testing.T, cfg *config.Config) {
				assert.Equal(t, "text", cfg.Log.Format)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear all relevant env vars
			os.Unsetenv("TRACELY_HOST")
			os.Unsetenv("TRACELY_PORT")
			os.Unsetenv("TRACELY_SQLITE_PATH")
			os.Unsetenv("TRACELY_LOG_LEVEL")
			os.Unsetenv("TRACELY_LOG_FORMAT")

			// Set the specific env var
			os.Setenv(tt.envKey, tt.envValue)
			defer os.Unsetenv(tt.envKey)

			cfg := config.New()
			LoadEnvConfig(cfg)
			tt.checkFunc(t, cfg)
		})
	}
}

func TestVersionVariables(t *testing.T) {
	// Just verify the version variables exist and have default values
	assert.Equal(t, "dev", version)
	assert.Equal(t, "unknown", buildTime)
}

func TestApplication_Shutdown(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18083

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	require.NotNil(t, app)

	// Test shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = app.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestApplication_Close(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18084

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	require.NotNil(t, app)

	// Test close
	err = app.Close()
	assert.NoError(t, err)
}

func TestApplication_RouterResponds(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18085

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	defer app.Close()

	// Test that router responds to health check
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	app.Router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestApplication_Run_ContextCancellation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18086

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	defer app.Close()

	// Create a cancellable context
	ctx, cancel := context.WithCancel(context.Background())

	// Start Run in a goroutine
	done := make(chan error, 1)
	go func() {
		done <- app.Run(ctx)
	}()

	// Give the server time to start
	time.Sleep(100 * time.Millisecond)

	// Cancel the context
	cancel()

	// Wait for Run to complete
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not complete after context cancellation")
	}
}

func TestApplication_ServerAddress(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Host = "127.0.0.1"
	cfg.Server.Port = 8888

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	defer app.Close()

	assert.Equal(t, "127.0.0.1:8888", app.Server.Addr)
}

func TestApplication_APIEndpoints(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 18087

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	defer app.Close()

	tests := []struct {
		name     string
		method   string
		path     string
		expected int
	}{
		{"health check", http.MethodGet, "/health", http.StatusOK},
		{"ready check", http.MethodGet, "/ready", http.StatusOK},
		// API endpoints require authentication, so expect 401
		{"list projects unauthorized", http.MethodGet, "/api/v1/projects", http.StatusUnauthorized},
		{"list traces unauthorized", http.MethodGet, "/api/v1/traces", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			app.Router.ServeHTTP(rec, req)
			assert.Equal(t, tt.expected, rec.Code)
		})
	}
}

func TestApplication_ConfigStored(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	cfg := config.New()
	cfg.Database.SQLitePath = dbPath
	cfg.Server.Port = 7777
	cfg.Server.Host = "10.0.0.5"

	app, err := NewApplication(cfg)
	require.NoError(t, err)
	defer app.Close()

	// Verify config is stored in application
	assert.Equal(t, cfg.Server.Port, app.Config.Server.Port)
	assert.Equal(t, cfg.Server.Host, app.Config.Server.Host)
	assert.Equal(t, cfg.Database.SQLitePath, app.Config.Database.SQLitePath)
}

func restoreEnv(key, value string) {
	if value == "" {
		os.Unsetenv(key)
	} else {
		os.Setenv(key, value)
	}
}
