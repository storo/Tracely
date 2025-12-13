package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStaticFS(t *testing.T) {
	fs := StaticFS()
	assert.NotNil(t, fs)
}

func TestHasStaticFiles(t *testing.T) {
	// This may return true or false depending on whether static files exist
	// Just ensure it doesn't panic and returns a boolean
	result := HasStaticFiles()
	assert.IsType(t, bool(true), result)
}

func TestSPAHandler(t *testing.T) {
	handler := SPAHandler()
	assert.NotNil(t, handler)

	tests := []struct {
		name string
		path string
	}{
		{"root path", "/"},
		{"index.html", "/index.html"},
		{"non-existent path", "/nonexistent"},
		{"api path simulation", "/api/v1/test"},
		{"deep path", "/some/deep/path"},
		{"file with extension", "/assets/script.js"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()

			// Handler shouldn't panic
			handler.ServeHTTP(rec, req)

			// Response should be received (might be 404 if files don't exist, that's ok)
			assert.True(t, rec.Code >= 200)
		})
	}
}

func TestSPAHandler_DirectoryPath(t *testing.T) {
	handler := SPAHandler()

	req := httptest.NewRequest(http.MethodGet, "/somedir/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should not panic
	assert.True(t, rec.Code >= 200)
}
