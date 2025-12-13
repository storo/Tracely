package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGraphExecutionLifecycle(t *testing.T) {
	ts := NewTestServer(t)

	// First create a trace to link the graph to
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "trace-for-graph",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	var graphID string

	t.Run("Create graph execution", func(t *testing.T) {
		body := map[string]any{
			"trace_id":      traceID,
			"graph_name":    "test-graph",
			"thread_id":     "thread-123",
			"initial_state": map[string]any{"input": "hello"},
		}

		resp := ts.Request("POST", "/api/v1/graph-executions", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, "test-graph", data["graph_name"])
		assert.Equal(t, traceID, data["trace_id"])

		graphID = data["id"].(string)
	})

	t.Run("Get graph execution by ID", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/graph-executions/"+graphID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, graphID, data["id"])
		assert.Equal(t, "test-graph", data["graph_name"])
	})

	t.Run("Get graph by trace ID", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID+"/graph", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, graphID, data["id"])
	})

	t.Run("Update graph execution with final state", func(t *testing.T) {
		body := map[string]any{
			"final_state": map[string]any{"output": "world", "status": "success"},
		}

		resp := ts.Request("PATCH", "/api/v1/graph-executions/"+graphID, body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotNil(t, data["final_state"])
	})

	t.Run("List graph executions", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/graph-executions", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.GreaterOrEqual(t, len(data), 1)
	})

	t.Run("Delete graph execution", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/graph-executions/"+graphID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("Get deleted graph returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/graph-executions/"+graphID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestGraphWithCheckpoints(t *testing.T) {
	ts := NewTestServer(t)

	// Create trace and graph
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "trace-with-checkpoints",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	graphResp := ts.Request("POST", "/api/v1/graph-executions", map[string]any{
		"trace_id":   traceID,
		"graph_name": "checkpoint-graph",
		"thread_id":  "thread-cp",
	})
	var graphResponse APIResponse
	ts.DecodeResponse(graphResp, &graphResponse)
	var graphData map[string]any
	require.NoError(t, json.Unmarshal(graphResponse.Data, &graphData))
	graphID := graphData["id"].(string)

	t.Run("Save checkpoint", func(t *testing.T) {
		body := map[string]any{
			"thread_id":   "thread-cp",
			"step_number": 1,
			"state":       map[string]any{"step": "first", "data": "checkpoint-data"},
		}

		resp := ts.Request("POST", "/api/v1/graph-executions/"+graphID+"/checkpoints", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, float64(1), data["step_number"])
	})

	t.Run("Save second checkpoint", func(t *testing.T) {
		body := map[string]any{
			"thread_id":   "thread-cp",
			"step_number": 2,
			"state":       map[string]any{"step": "second", "data": "more-data"},
		}

		resp := ts.Request("POST", "/api/v1/graph-executions/"+graphID+"/checkpoints", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})
}

func TestGraphWithNodeExecutions(t *testing.T) {
	ts := NewTestServer(t)

	// Create trace and graph
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "trace-with-nodes",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	graphResp := ts.Request("POST", "/api/v1/graph-executions", map[string]any{
		"trace_id":   traceID,
		"graph_name": "node-graph",
		"thread_id":  "thread-node",
	})
	var graphResponse APIResponse
	ts.DecodeResponse(graphResp, &graphResponse)
	var graphData map[string]any
	require.NoError(t, json.Unmarshal(graphResponse.Data, &graphData))
	graphID := graphData["id"].(string)

	t.Run("Add node execution", func(t *testing.T) {
		body := map[string]any{
			"node_name":   "process_input",
			"input_state": map[string]any{"raw_input": "hello"},
		}

		resp := ts.Request("POST", "/api/v1/graph-executions/"+graphID+"/nodes", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, "process_input", data["node_name"])
	})

	t.Run("Add second node execution", func(t *testing.T) {
		body := map[string]any{
			"node_name":    "generate_response",
			"input_state":  map[string]any{"processed": true},
			"output_state": map[string]any{"response": "world"},
		}

		resp := ts.Request("POST", "/api/v1/graph-executions/"+graphID+"/nodes", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})
}

func TestGraphValidation(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Create graph without trace_id fails", func(t *testing.T) {
		body := map[string]any{
			"graph_name": "test-graph",
		}

		resp := ts.Request("POST", "/api/v1/graph-executions", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Create graph without graph_name fails", func(t *testing.T) {
		// Create a trace first
		traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
			"name":       "temp-trace",
			"project_id": ts.ProjectID,
		})
		var traceResponse APIResponse
		ts.DecodeResponse(traceResp, &traceResponse)
		var traceData map[string]any
		require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
		traceID := traceData["id"].(string)

		body := map[string]any{
			"trace_id": traceID,
		}

		resp := ts.Request("POST", "/api/v1/graph-executions", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get non-existent graph returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/graph-executions/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
