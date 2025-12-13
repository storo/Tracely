// Package config handles application configuration.
package config

import (
	"fmt"
	"time"
)

// Config holds all configuration for the application.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	Ingestion IngestionConfig `yaml:"ingestion"`
	Log       LogConfig       `yaml:"log"`
	Features  FeaturesConfig  `yaml:"features"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Host            string        `yaml:"host" env:"TRACELY_HOST"`
	Port            int           `yaml:"port" env:"TRACELY_PORT"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

// Address returns the server address in host:port format.
func (c ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// DatabaseConfig holds database configuration.
type DatabaseConfig struct {
	Driver   string `yaml:"driver" env:"TRACELY_DB_DRIVER"`
	Host     string `yaml:"host" env:"TRACELY_DB_HOST"`
	Port     int    `yaml:"port" env:"TRACELY_DB_PORT"`
	Database string `yaml:"database" env:"TRACELY_DB_NAME"`
	Username string `yaml:"username" env:"TRACELY_DB_USER"`
	Password string `yaml:"password" env:"TRACELY_DB_PASSWORD"`
	SSLMode  string `yaml:"ssl_mode" env:"TRACELY_DB_SSL_MODE"`

	// SQLite specific
	SQLitePath string `yaml:"sqlite_path" env:"TRACELY_SQLITE_PATH"`

	// Connection pool
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

// DSN returns the database connection string.
func (c DatabaseConfig) DSN() string {
	switch c.Driver {
	case "sqlite":
		return c.SQLitePath
	case "postgres":
		if c.Password != "" {
			return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
				c.Username, c.Password, c.Host, c.Port, c.Database, c.SSLMode)
		}
		return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s",
			c.Username, c.Host, c.Port, c.Database, c.SSLMode)
	default:
		return ""
	}
}

// IsSQLite returns true if using SQLite driver.
func (c DatabaseConfig) IsSQLite() bool {
	return c.Driver == "sqlite"
}

// IsPostgres returns true if using PostgreSQL driver.
func (c DatabaseConfig) IsPostgres() bool {
	return c.Driver == "postgres"
}

// IngestionConfig holds ingestion pipeline configuration.
type IngestionConfig struct {
	BatchSize    int           `yaml:"batch_size"`
	BatchTimeout time.Duration `yaml:"batch_timeout"`
	Workers      int           `yaml:"workers"`
	QueueSize    int           `yaml:"queue_size"`
	AsyncEnabled bool          `yaml:"async_enabled"`
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level  string `yaml:"level" env:"TRACELY_LOG_LEVEL"`
	Format string `yaml:"format" env:"TRACELY_LOG_FORMAT"`
}

// FeaturesConfig holds feature flags.
type FeaturesConfig struct {
	LangGraphSupport   bool `yaml:"langgraph_support"`
	GraphVisualization bool `yaml:"graph_visualization"`
	CheckpointStorage  bool `yaml:"checkpoint_storage"`
	PromptManagement   bool `yaml:"prompt_management"`
	Evaluations        bool `yaml:"evaluations"`
}

// Option is a functional option for configuring Config.
type Option func(*Config)

// New creates a new Config with default values.
func New(opts ...Option) *Config {
	cfg := &Config{
		Server: ServerConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			ReadTimeout:     30 * time.Second,
			WriteTimeout:    30 * time.Second,
			ShutdownTimeout: 10 * time.Second,
		},
		Database: DatabaseConfig{
			Driver:          "sqlite",
			SQLitePath:      "./data/tracely.db",
			SSLMode:         "disable",
			MaxOpenConns:    25,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
		},
		Ingestion: IngestionConfig{
			BatchSize:    100,
			BatchTimeout: 5 * time.Second,
			Workers:      4,
			QueueSize:    10000,
			AsyncEnabled: true,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "json",
		},
		Features: FeaturesConfig{
			LangGraphSupport:   true,
			GraphVisualization: true,
			CheckpointStorage:  true,
			PromptManagement:   true,
			Evaluations:        true,
		},
	}

	for _, opt := range opts {
		opt(cfg)
	}

	return cfg
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	// Server validation
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Database validation
	switch c.Database.Driver {
	case "sqlite":
		if c.Database.SQLitePath == "" {
			return fmt.Errorf("sqlite path is required")
		}
	case "postgres":
		if c.Database.Host == "" {
			return fmt.Errorf("postgres host is required")
		}
	default:
		return fmt.Errorf("invalid database driver: %s", c.Database.Driver)
	}

	// Ingestion validation
	if c.Ingestion.BatchSize <= 0 {
		return fmt.Errorf("invalid batch size: %d", c.Ingestion.BatchSize)
	}
	if c.Ingestion.Workers <= 0 {
		return fmt.Errorf("invalid workers count: %d", c.Ingestion.Workers)
	}

	return nil
}

// Clone creates a deep copy of the configuration.
func (c *Config) Clone() *Config {
	clone := *c
	return &clone
}

// WithServerPort sets the server port.
func WithServerPort(port int) Option {
	return func(c *Config) {
		c.Server.Port = port
	}
}

// WithDatabaseDriver sets the database driver.
func WithDatabaseDriver(driver string) Option {
	return func(c *Config) {
		c.Database.Driver = driver
	}
}

// WithLogLevel sets the log level.
func WithLogLevel(level string) Option {
	return func(c *Config) {
		c.Log.Level = level
	}
}

// WithSQLitePath sets the SQLite database path.
func WithSQLitePath(path string) Option {
	return func(c *Config) {
		c.Database.SQLitePath = path
	}
}
