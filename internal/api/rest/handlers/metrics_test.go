package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMetricsHandler_ServeHTTP(t *testing.T) {
	handler := MetricsHandler()

	t.Run("returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("returns Prometheus format content type", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		contentType := w.Header().Get("Content-Type")
		// Prometheus handler returns text/plain or text/plain; charset=utf-8
		assert.True(t, strings.HasPrefix(contentType, "text/plain"), "Content-Type should be text/plain")
	})

	t.Run("response contains Go runtime metrics", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/metrics", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		body := w.Body.String()
		// Prometheus Go client always exports these metrics
		assert.Contains(t, body, "go_goroutines")
		assert.Contains(t, body, "go_gc")
	})
}
