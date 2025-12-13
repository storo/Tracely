package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTraceLifecycle(t *testing.T) {
	ts := NewTestServer(t)

	var traceID string

	t.Run("Create trace", func(t *testing.T) {
		body := map[string]any{
			"name":       "test-trace",
			"project_id": ts.ProjectID,
			"input":      map[string]any{"prompt": "Hello"},
			"metadata":   map[string]any{"env": "test"},
		}

		resp := ts.Request("POST", "/api/v1/traces", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, "test-trace", data["name"])

		traceID = data["id"].(string)
	})

	t.Run("Get trace by ID", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, traceID, data["id"])
		assert.Equal(t, "test-trace", data["name"])
	})

	t.Run("Update trace", func(t *testing.T) {
		body := map[string]any{
			"name":   "updated-trace",
			"output": map[string]any{"response": "World"},
			"status": "COMPLETED",
		}

		resp := ts.Request("PATCH", "/api/v1/traces/"+traceID, body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "updated-trace", data["name"])
	})

	t.Run("List traces", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces?project_id="+ts.ProjectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.GreaterOrEqual(t, len(data), 1)
	})

	t.Run("Delete trace", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/traces/"+traceID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("Get deleted trace returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestTraceWithObservations(t *testing.T) {
	ts := NewTestServer(t)

	// Create trace
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "trace-with-obs",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	t.Run("Create observation", func(t *testing.T) {
		body := map[string]any{
			"trace_id": traceID,
			"name":     "test-span",
			"type":     "SPAN",
			"input":    map[string]any{"data": "input"},
		}

		resp := ts.Request("POST", "/api/v1/observations", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("Get observations by trace", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID+"/observations", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Len(t, data, 1)
		assert.Equal(t, "test-span", data[0]["name"])
	})
}

func TestTraceValidation(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Create trace without name fails", func(t *testing.T) {
		body := map[string]any{
			"project_id": ts.ProjectID,
		}

		resp := ts.Request("POST", "/api/v1/traces", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Create trace without project_id fails", func(t *testing.T) {
		body := map[string]any{
			"name": "test-trace",
		}

		resp := ts.Request("POST", "/api/v1/traces", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get non-existent trace returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
