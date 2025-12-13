// Package main provides the entry point for the Tracely server.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/storo/tracely/internal/api/server"
	"github.com/storo/tracely/internal/config"
	"github.com/storo/tracely/internal/repository/sqlite"
	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/internal/web"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

// Application holds all the components of the Tracely server.
type Application struct {
	Server *http.Server
	DB     *sqlite.DB
	Router http.Handler
	Logger zerolog.Logger
	Config *config.Config
}

// NewApplication creates and initializes a new Application with all dependencies wired up.
func NewApplication(cfg *config.Config) (*Application, error) {
	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Initialize logger
	logger := SetupLogger(cfg.Log)
	logger.Info().
		Str("version", version).
		Str("address", cfg.Server.Address()).
		Str("database", cfg.Database.Driver).
		Msg("Initializing Tracely server")

	// Ensure data directory exists for SQLite
	if cfg.Database.IsSQLite() {
		dir := filepath.Dir(cfg.Database.SQLitePath)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("failed to create data directory: %w", err)
			}
		}
	}

	// Initialize database
	db, err := sqlite.NewDB(cfg.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Run migrations
	logger.Info().Msg("Running database migrations")
	if err := db.RunMigrations(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)

	// Initialize repositories
	projectRepo := sqlite.NewProjectRepository(db)
	traceRepo := sqlite.NewTraceRepository(db)
	obsRepo := sqlite.NewObservationRepository(db)
	scoreRepo := sqlite.NewScoreRepository(db)
	graphRepo := sqlite.NewGraphExecutionRepository(db)

	// Initialize services
	projectService := service.NewProjectService(projectRepo, traceRepo, obsRepo)
	traceService := service.NewTraceService(traceRepo, projectRepo)
	obsService := service.NewObservationService(obsRepo, traceRepo)
	scoreService := service.NewScoreService(scoreRepo, traceRepo, obsRepo)
	graphService := service.NewGraphService(graphRepo, traceRepo)
	ingestionService := service.NewIngestionService(traceRepo, obsRepo, scoreRepo, projectRepo)

	// Create router
	router := server.NewRouter(server.RouterConfig{
		Logger:           logger,
		ProjectService:   projectService,
		TraceService:     traceService,
		ObsService:       obsService,
		ScoreService:     scoreService,
		GraphService:     graphService,
		IngestionService: ingestionService,
	})

	// Log frontend status
	if web.HasStaticFiles() {
		logger.Info().Msg("Frontend is embedded and will be served at /")
	} else {
		logger.Warn().Msg("Frontend not built - run 'cd web && npm run build' and rebuild server")
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  120 * time.Second,
	}

	return &Application{
		Server: srv,
		DB:     db,
		Router: router,
		Logger: logger,
		Config: cfg,
	}, nil
}

// Run starts the HTTP server and blocks until shutdown signal is received.
func (app *Application) Run(ctx context.Context) error {
	// Start server in a goroutine
	errCh := make(chan error, 1)
	go func() {
		app.Logger.Info().Str("address", app.Config.Server.Address()).Msg("Server listening")
		if err := app.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	// Wait for context cancellation or server error
	select {
	case <-ctx.Done():
		app.Logger.Info().Msg("Shutting down server...")
	case err := <-errCh:
		return fmt.Errorf("server failed: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the application.
func (app *Application) Shutdown(ctx context.Context) error {
	var errs []error

	// Shutdown HTTP server
	if err := app.Server.Shutdown(ctx); err != nil {
		app.Logger.Error().Err(err).Msg("Server forced to shutdown")
		errs = append(errs, err)
	}

	// Close database connection
	if err := app.DB.Close(); err != nil {
		app.Logger.Error().Err(err).Msg("Failed to close database")
		errs = append(errs, err)
	}

	app.Logger.Info().Msg("Server stopped")

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}
	return nil
}

// Close releases all application resources.
func (app *Application) Close() error {
	return app.DB.Close()
}

func main() {
	// Parse command line flags
	var (
		configPath = flag.String("config", "", "Path to configuration file")
		port       = flag.Int("port", 0, "Server port (overrides config)")
		dbPath     = flag.String("db", "", "SQLite database path (overrides config)")
		logLevel   = flag.String("log-level", "", "Log level: debug, info, warn, error")
		showVer    = flag.Bool("version", false, "Show version and exit")
	)
	flag.Parse()

	if *showVer {
		fmt.Printf("Tracely %s (built %s)\n", version, buildTime)
		os.Exit(0)
	}

	// Initialize configuration
	cfg := config.New()

	// Load from config file if provided
	if *configPath != "" {
		fileCfg, err := config.LoadFromFile(*configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
			os.Exit(1)
		}
		cfg = fileCfg
	}

	// Override with flags
	if *port > 0 {
		cfg.Server.Port = *port
	}
	if *dbPath != "" {
		cfg.Database.SQLitePath = *dbPath
	}
	if *logLevel != "" {
		cfg.Log.Level = *logLevel
	}

	// Override with environment variables
	LoadEnvConfig(cfg)

	// Create application
	app, err := NewApplication(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize application: %v\n", err)
		os.Exit(1)
	}

	// Create context that will be cancelled on interrupt
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		cancel()
	}()

	// Run the application
	if err := app.Run(ctx); err != nil {
		app.Logger.Fatal().Err(err).Msg("Application failed")
	}

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), app.Config.Server.ShutdownTimeout)
	defer shutdownCancel()

	if err := app.Shutdown(shutdownCtx); err != nil {
		app.Logger.Error().Err(err).Msg("Shutdown failed")
		shutdownCancel()
		os.Exit(1)
	}
}

// SetupLogger creates a zerolog logger based on configuration.
func SetupLogger(cfg config.LogConfig) zerolog.Logger {
	// Set log level
	level := zerolog.InfoLevel
	switch cfg.Level {
	case "debug":
		level = zerolog.DebugLevel
	case "warn":
		level = zerolog.WarnLevel
	case "error":
		level = zerolog.ErrorLevel
	}
	zerolog.SetGlobalLevel(level)

	// Configure output format
	var logger zerolog.Logger
	if cfg.Format == "console" || cfg.Format == "text" {
		logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}).
			With().Timestamp().Logger()
	} else {
		logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
	}

	return logger
}

// LoadEnvConfig loads configuration from environment variables.
func LoadEnvConfig(cfg *config.Config) {
	if host := os.Getenv("TRACELY_HOST"); host != "" {
		cfg.Server.Host = host
	}
	if port := os.Getenv("TRACELY_PORT"); port != "" {
		var p int
		if _, err := fmt.Sscanf(port, "%d", &p); err == nil {
			cfg.Server.Port = p
		}
	}
	if dbPath := os.Getenv("TRACELY_SQLITE_PATH"); dbPath != "" {
		cfg.Database.SQLitePath = dbPath
	}
	if logLevel := os.Getenv("TRACELY_LOG_LEVEL"); logLevel != "" {
		cfg.Log.Level = logLevel
	}
	if logFormat := os.Getenv("TRACELY_LOG_FORMAT"); logFormat != "" {
		cfg.Log.Format = logFormat
	}
}
