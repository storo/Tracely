// Package e2e provides end-to-end tests for the Tracely API.
package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/storo/tracely/internal/api/server"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/repository/sqlite"
	"github.com/storo/tracely/internal/service"
)

// TestServer wraps an httptest.Server with helper methods for E2E tests.
type TestServer struct {
	*httptest.Server
	DB         *sqlite.DB
	APIKey     string
	ProjectID  string
	t          *testing.T
}

// NewTestServer creates a new test server with an in-memory database.
func NewTestServer(t *testing.T) *TestServer {
	t.Helper()

	// Create in-memory database
	db, err := sqlite.NewDB(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Run migrations
	if err := db.RunMigrations(); err != nil {
		db.Close()
		t.Fatalf("Failed to run migrations: %v", err)
	}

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

	// Create router with silent logger for tests
	logger := zerolog.Nop()
	router := server.NewRouter(server.RouterConfig{
		Logger:           logger,
		ProjectService:   projectService,
		TraceService:     traceService,
		ObsService:       obsService,
		ScoreService:     scoreService,
		GraphService:     graphService,
		IngestionService: ingestionService,
	})

	// Create test server
	srv := httptest.NewServer(router)

	ts := &TestServer{
		Server: srv,
		DB:     db,
		t:      t,
	}

	// Setup test project and API key
	ts.setupTestProject(projectService)

	// Cleanup on test completion
	t.Cleanup(func() {
		srv.Close()
		db.Close()
	})

	return ts
}

// setupTestProject creates a test project with an API key.
func (ts *TestServer) setupTestProject(projectService service.ProjectService) {
	ts.t.Helper()

	// Create test project
	project, err := projectService.Create(ts.t.Context(), service.CreateProjectInput{
		Name:        "test-project",
		Description: strPtr("Test project for E2E tests"),
	})
	if err != nil {
		ts.t.Fatalf("Failed to create test project: %v", err)
	}
	ts.ProjectID = project.ID

	// Create API key
	apiKey, err := projectService.CreateAPIKey(ts.t.Context(), project.ID, service.CreateAPIKeyInput{
		Name:    "test-key",
		KeyType: domain.APIKeyTypeSecret,
	})
	if err != nil {
		ts.t.Fatalf("Failed to create test API key: %v", err)
	}
	ts.APIKey = apiKey.PublicKey
}

// Request makes an HTTP request to the test server.
func (ts *TestServer) Request(method, path string, body any) *http.Response {
	ts.t.Helper()

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			ts.t.Fatalf("Failed to marshal request body: %v", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, ts.URL+path, bodyReader)
	if err != nil {
		ts.t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", ts.APIKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ts.t.Fatalf("Failed to make request: %v", err)
	}

	return resp
}

// RequestNoAuth makes an HTTP request without authentication.
func (ts *TestServer) RequestNoAuth(method, path string, body any) *http.Response {
	ts.t.Helper()

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			ts.t.Fatalf("Failed to marshal request body: %v", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, ts.URL+path, bodyReader)
	if err != nil {
		ts.t.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ts.t.Fatalf("Failed to make request: %v", err)
	}

	return resp
}

// DecodeResponse decodes a JSON response body into the target.
func (ts *TestServer) DecodeResponse(resp *http.Response, target any) {
	ts.t.Helper()
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		ts.t.Fatalf("Failed to decode response: %v", err)
	}
}

// APIResponse represents a standard API response.
type APIResponse struct {
	Data json.RawMessage `json:"data"`
	Meta *APIMeta        `json:"meta,omitempty"`
}

// APIMeta represents pagination metadata.
type APIMeta struct {
	Total  int64 `json:"total"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

// APIError represents an API error response.
type APIError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Helper functions

func strPtr(s string) *string {
	return &s
}
