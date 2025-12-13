package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
)

// contextKey is a custom type for context keys to avoid collisions.
type contextKey string

const (
	// projectContextKey is the key for storing the project in context.
	projectContextKey contextKey = "project"

	// APIKeyHeader is the header name for API key authentication.
	APIKeyHeader = "X-API-Key"
)

// Auth returns a middleware that authenticates requests using API keys.
func Auth(projectService service.ProjectService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := extractAPIKey(r)
			if apiKey == "" {
				rest.Unauthorized(w, "API key is required")
				return
			}

			project, err := projectService.GetByAPIKey(r.Context(), apiKey)
			if err != nil {
				rest.Unauthorized(w, "Invalid API key")
				return
			}

			// Add project to context
			ctx := context.WithValue(r.Context(), projectContextKey, project)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractAPIKey extracts the API key from request headers.
// It checks X-API-Key header first, then Authorization: Bearer header.
func extractAPIKey(r *http.Request) string {
	// Check X-API-Key header
	apiKey := r.Header.Get(APIKeyHeader)
	if apiKey != "" {
		return apiKey
	}

	// Check Authorization header for Bearer token
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}

	return ""
}

// GetProjectFromContext retrieves the authenticated project from context.
func GetProjectFromContext(ctx context.Context) *domain.Project {
	project, ok := ctx.Value(projectContextKey).(*domain.Project)
	if !ok {
		return nil
	}
	return project
}
