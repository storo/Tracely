package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuthRequired(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Request without API key returns 401", func(t *testing.T) {
		resp := ts.RequestNoAuth("GET", "/api/v1/traces", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

		var errResp APIError
		ts.DecodeResponse(resp, &errResp)
		assert.Equal(t, "UNAUTHORIZED", errResp.Error.Code)
	})

	t.Run("Request with invalid API key returns 401", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/traces", nil)
		req.Header.Set("X-API-Key", "invalid-key")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Request with valid API key returns success", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestHealthEndpointsNoAuth(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Health endpoint works without auth", func(t *testing.T) {
		resp := ts.RequestNoAuth("GET", "/health", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Ready endpoint works without auth", func(t *testing.T) {
		resp := ts.RequestNoAuth("GET", "/ready", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestBearerTokenAuth(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Authorization Bearer header works", func(t *testing.T) {
		req, _ := http.NewRequest("GET", ts.URL+"/api/v1/traces", nil)
		req.Header.Set("Authorization", "Bearer "+ts.APIKey)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Failed to make request: %v", err)
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
