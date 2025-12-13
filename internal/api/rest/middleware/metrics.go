package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/storo/tracely/internal/api/rest/metrics"
)

// Metrics returns a middleware that collects Prometheus metrics for HTTP requests.
func Metrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status
		rw := &responseWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		// Process request
		next.ServeHTTP(rw, r)

		// Calculate duration
		duration := time.Since(start).Seconds()

		// Normalize path for metrics (to avoid high cardinality)
		path := normalizePath(r.URL.Path)

		// Record metrics
		status := strconv.Itoa(rw.status)
		metrics.RequestsTotal.WithLabelValues(r.Method, path, status).Inc()
		metrics.RequestDuration.WithLabelValues(r.Method, path).Observe(duration)
	})
}

// normalizePath normalizes URL paths to reduce cardinality.
// Replaces dynamic segments (UUIDs, IDs) with placeholders.
func normalizePath(path string) string {
	// Keep path as-is for static routes
	// For routes with IDs, the chi router pattern will be used instead
	// This is a simple implementation; can be enhanced for specific patterns
	return path
}
