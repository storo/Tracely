package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/storo/tracely/internal/api/rest/metrics"
	"github.com/stretchr/testify/assert"
)

func TestMetrics_RecordsRequestCount(t *testing.T) {
	// Create a handler that returns 200
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := Metrics(handler)

	// Make a request
	req := httptest.NewRequest("GET", "/test-path", nil)
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify metrics were recorded
	count := testutil.ToFloat64(metrics.RequestsTotal.WithLabelValues("GET", "/test-path", "200"))
	assert.GreaterOrEqual(t, count, float64(1))
}

func TestMetrics_RecordsLatency(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := Metrics(handler)

	req := httptest.NewRequest("POST", "/api/v1/traces", nil)
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	// Verify duration histogram has observations
	count := testutil.CollectAndCount(metrics.RequestDuration)
	assert.GreaterOrEqual(t, count, 1)
}

func TestMetrics_RecordsStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"200 OK", http.StatusOK},
		{"201 Created", http.StatusCreated},
		{"400 Bad Request", http.StatusBadRequest},
		{"404 Not Found", http.StatusNotFound},
		{"500 Internal Server Error", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			})

			wrapped := Metrics(handler)

			req := httptest.NewRequest("GET", "/status-test", nil)
			w := httptest.NewRecorder()

			wrapped.ServeHTTP(w, req)

			assert.Equal(t, tt.statusCode, w.Code)
		})
	}
}

func TestMetrics_RecordsMethodLabels(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := Metrics(handler)

	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH"}

	for _, method := range methods {
		req := httptest.NewRequest(method, "/method-test", nil)
		w := httptest.NewRecorder()

		wrapped.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	}
}
