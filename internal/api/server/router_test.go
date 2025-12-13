package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/storo/tracely/test/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestNewRouter_HealthEndpoints(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := RouterConfig{
		Logger:         zerolog.Nop(),
		ProjectService: mocks.NewMockProjectService(ctrl),
		TraceService:   mocks.NewMockTraceService(ctrl),
		ObsService:     mocks.NewMockObservationService(ctrl),
		ScoreService:   mocks.NewMockScoreService(ctrl),
		GraphService:   mocks.NewMockGraphService(ctrl),
	}

	router := NewRouter(cfg)

	t.Run("GET /health returns 200", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("GET /ready returns 200 when ready", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ready", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestNewRouter_RequiresAuth(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := RouterConfig{
		Logger:         zerolog.Nop(),
		ProjectService: mocks.NewMockProjectService(ctrl),
		TraceService:   mocks.NewMockTraceService(ctrl),
		ObsService:     mocks.NewMockObservationService(ctrl),
		ScoreService:   mocks.NewMockScoreService(ctrl),
		GraphService:   mocks.NewMockGraphService(ctrl),
	}

	router := NewRouter(cfg)

	t.Run("API endpoints require auth", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/traces", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestNewRouter_Routes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cfg := RouterConfig{
		Logger:         zerolog.Nop(),
		ProjectService: mocks.NewMockProjectService(ctrl),
		TraceService:   mocks.NewMockTraceService(ctrl),
		ObsService:     mocks.NewMockObservationService(ctrl),
		ScoreService:   mocks.NewMockScoreService(ctrl),
		GraphService:   mocks.NewMockGraphService(ctrl),
	}

	router := NewRouter(cfg)

	tests := []struct {
		method string
		path   string
	}{
		// Health
		{"GET", "/health"},
		{"GET", "/ready"},
		// Would need auth + mocks for full test
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Should not return 404 (route exists)
			assert.NotEqual(t, http.StatusNotFound, w.Code)
		})
	}
}

func TestNotFound(t *testing.T) {
	handler := NotFound()

	req := httptest.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestMethodNotAllowed(t *testing.T) {
	handler := MethodNotAllowed()

	req := httptest.NewRequest("POST", "/health", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}
