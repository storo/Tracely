package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObservationLifecycle(t *testing.T) {
	ts := NewTestServer(t)

	// Create a trace first
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "obs-lifecycle-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	var obsID string

	t.Run("Create observation", func(t *testing.T) {
		body := map[string]any{
			"trace_id": traceID,
			"name":     "test-observation",
			"type":     "SPAN",
			"input":    map[string]any{"query": "test input"},
		}

		resp := ts.Request("POST", "/api/v1/observations", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, "test-observation", data["name"])

		obsID = data["id"].(string)
	})

	t.Run("Get observation by ID", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/observations/"+obsID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, obsID, data["id"])
		assert.Equal(t, "test-observation", data["name"])
	})

	t.Run("Update observation", func(t *testing.T) {
		body := map[string]any{
			"output":   map[string]any{"result": "test output"},
			"metadata": map[string]any{"updated": true},
		}

		resp := ts.Request("PATCH", "/api/v1/observations/"+obsID, body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "test-observation", data["name"]) // name unchanged
		assert.NotNil(t, data["output"])
	})

	t.Run("Get observations by trace", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID+"/observations", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.GreaterOrEqual(t, len(data), 1)
	})

	t.Run("Delete observation", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/observations/"+obsID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("Get deleted observation returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/observations/"+obsID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestObservationHierarchy(t *testing.T) {
	ts := NewTestServer(t)

	// Create a trace
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "hierarchy-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	// Create parent observation
	parentResp := ts.Request("POST", "/api/v1/observations", map[string]any{
		"trace_id": traceID,
		"name":     "parent-span",
		"type":     "SPAN",
	})
	var parentResponse APIResponse
	ts.DecodeResponse(parentResp, &parentResponse)
	var parentData map[string]any
	require.NoError(t, json.Unmarshal(parentResponse.Data, &parentData))
	parentID := parentData["id"].(string)

	t.Run("Create child observation with parent", func(t *testing.T) {
		body := map[string]any{
			"trace_id":  traceID,
			"parent_id": parentID,
			"name":      "child-span",
			"type":      "SPAN",
		}

		resp := ts.Request("POST", "/api/v1/observations", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, parentID, data["parent_id"])
	})

	t.Run("Get all observations includes hierarchy", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID+"/observations", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Len(t, data, 2) // parent + child
	})
}

func TestObservationGeneration(t *testing.T) {
	ts := NewTestServer(t)

	// Create a trace
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "generation-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	t.Run("Create GENERATION type observation", func(t *testing.T) {
		body := map[string]any{
			"trace_id": traceID,
			"name":     "llm-call",
			"type":     "GENERATION",
			"model":    "gpt-4",
			"input":    map[string]any{"prompt": "Hello, world!"},
			"output":   map[string]any{"response": "Hi there!"},
			"usage": map[string]any{
				"input_tokens":  10,
				"output_tokens": 5,
			},
		}

		resp := ts.Request("POST", "/api/v1/observations", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "llm-call", data["name"])
		assert.Equal(t, "GENERATION", data["type"])
	})
}

func TestObservationValidation(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Create observation without trace_id fails", func(t *testing.T) {
		body := map[string]any{
			"name": "missing-trace",
			"type": "SPAN",
		}

		resp := ts.Request("POST", "/api/v1/observations", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Create observation without name fails", func(t *testing.T) {
		body := map[string]any{
			"trace_id": "some-trace",
			"type":     "SPAN",
		}

		resp := ts.Request("POST", "/api/v1/observations", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get non-existent observation returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/observations/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Update non-existent observation returns 404", func(t *testing.T) {
		body := map[string]any{
			"name": "Updated",
		}

		resp := ts.Request("PATCH", "/api/v1/observations/nonexistent-id", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Delete non-existent observation returns 404", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/observations/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
