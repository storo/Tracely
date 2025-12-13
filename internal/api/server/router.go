package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/api/rest/handlers"
	"github.com/storo/tracely/internal/api/rest/middleware"
	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/internal/web"
)

// RouterConfig contains configuration for the router.
type RouterConfig struct {
	Logger           zerolog.Logger
	ProjectService   service.ProjectService
	TraceService     service.TraceService
	ObsService       service.ObservationService
	ScoreService     service.ScoreService
	GraphService     service.GraphService
	IngestionService service.IngestionService
}

// NewRouter creates a new chi router with all routes configured.
func NewRouter(cfg RouterConfig) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Recovery)
	r.Use(middleware.Metrics)
	r.Use(middleware.Logging(cfg.Logger))
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)

	// Create handlers
	healthHandler := handlers.NewHealthHandler()
	traceHandler := handlers.NewTraceHandler(cfg.TraceService)
	obsHandler := handlers.NewObservationHandler(cfg.ObsService)
	scoreHandler := handlers.NewScoreHandler(cfg.ScoreService)
	graphHandler := handlers.NewGraphHandler(cfg.GraphService)
	projectHandler := handlers.NewProjectHandler(cfg.ProjectService)
	ingestionHandler := handlers.NewIngestionHandler(cfg.IngestionService)

	// Health endpoints (no auth required)
	r.Get("/health", healthHandler.Health)
	r.Get("/ping", healthHandler.Ping)
	r.Get("/ready", healthHandler.Ready)

	// Metrics endpoint (no auth required)
	r.Handle("/metrics", handlers.MetricsHandler())

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Apply auth middleware to all API routes
		r.Use(middleware.Auth(cfg.ProjectService))

		// Traces
		r.Route("/traces", func(r chi.Router) {
			r.Post("/", traceHandler.Create)
			r.Get("/", traceHandler.List)
			r.Get("/{id}", traceHandler.GetByID)
			r.Patch("/{id}", traceHandler.Update)
			r.Delete("/{id}", traceHandler.Delete)
			r.Get("/{traceId}/observations", obsHandler.GetByTraceID)
			r.Get("/{traceId}/scores", scoreHandler.GetByTraceID)
			r.Get("/{traceId}/graph", graphHandler.GetByTraceID)
		})

		// Observations
		r.Route("/observations", func(r chi.Router) {
			r.Post("/", obsHandler.Create)
			r.Get("/{id}", obsHandler.GetByID)
			r.Patch("/{id}", obsHandler.Update)
			r.Delete("/{id}", obsHandler.Delete)
		})

		// Scores
		r.Route("/scores", func(r chi.Router) {
			r.Post("/", scoreHandler.Create)
			r.Get("/{id}", scoreHandler.GetByID)
			r.Patch("/{id}", scoreHandler.Update)
			r.Delete("/{id}", scoreHandler.Delete)
		})

		// Graph executions
		r.Route("/graph-executions", func(r chi.Router) {
			r.Get("/", graphHandler.List)
			r.Post("/", graphHandler.Create)
			r.Get("/{id}", graphHandler.GetByID)
			r.Patch("/{id}", graphHandler.Update)
			r.Delete("/{id}", graphHandler.Delete)
			r.Post("/{id}/checkpoints", graphHandler.SaveCheckpoint)
			r.Post("/{id}/nodes", graphHandler.AddNodeExecution)
		})

		// Projects
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", projectHandler.List)
			r.Post("/", projectHandler.Create)
			r.Get("/{id}", projectHandler.GetByID)
			r.Patch("/{id}", projectHandler.Update)
			r.Delete("/{id}", projectHandler.Delete)
			r.Get("/{id}/stats", projectHandler.GetStats)
			r.Post("/{id}/api-keys", projectHandler.CreateAPIKey)
			r.Delete("/{id}/api-keys/{keyId}", projectHandler.RevokeAPIKey)
		})

		// Events (batch ingestion)
		r.Route("/events", func(r chi.Router) {
			r.Post("/batch", ingestionHandler.BatchIngest)
		})
	})

	// Serve embedded frontend (SPA with fallback to index.html)
	r.Handle("/*", web.SPAHandler())

	return r
}

// SetHealthReady sets the health handler ready state.
func SetHealthReady(r *chi.Mux, ready bool) {
	// This is a helper that would need to be implemented differently
	// if we need to control ready state externally.
	// For now, the health handler manages its own state.
}

// NotFound returns a 404 handler.
func NotFound() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest.Error(w, http.StatusNotFound, rest.CodeNotFound, "Resource not found")
	}
}

// MethodNotAllowed returns a 405 handler.
func MethodNotAllowed() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest.Error(w, http.StatusMethodNotAllowed, rest.CodeValidationError, "Method not allowed")
	}
}
