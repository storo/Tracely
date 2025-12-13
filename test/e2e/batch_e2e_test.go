package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBatchIngestMixedEvents(t *testing.T) {
	ts := NewTestServer(t)

	// First create a trace that we can reference
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "existing-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	existingTraceID := traceData["id"].(string)

	t.Run("Batch ingest with mixed event types", func(t *testing.T) {
		body := map[string]any{
			"events": []map[string]any{
				{
					"type": "trace",
					"body": map[string]any{
						"name":       "batch-trace-1",
						"project_id": ts.ProjectID,
					},
				},
				{
					"type": "observation",
					"body": map[string]any{
						"trace_id": existingTraceID,
						"name":     "batch-obs-1",
						"type":     "SPAN",
					},
				},
				{
					"type": "score",
					"body": map[string]any{
						"trace_id": existingTraceID,
						"name":     "batch-score-1",
						"value":    0.95,
					},
				},
			},
		}

		resp := ts.Request("POST", "/api/v1/events/batch", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, float64(3), data["processed"])
	})

	t.Run("Verify trace was created", func(t *testing.T) {
		// List traces and verify our batch trace exists
		resp := ts.Request("GET", "/api/v1/traces?project_id="+ts.ProjectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var traces []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &traces))

		found := false
		for _, trace := range traces {
			if trace["name"] == "batch-trace-1" {
				found = true
				break
			}
		}
		assert.True(t, found, "Batch-created trace should exist")
	})

	t.Run("Verify observation was created", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+existingTraceID+"/observations", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var observations []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &observations))

		found := false
		for _, obs := range observations {
			if obs["name"] == "batch-obs-1" {
				found = true
				break
			}
		}
		assert.True(t, found, "Batch-created observation should exist")
	})

	t.Run("Verify score was created", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+existingTraceID+"/scores", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var scores []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &scores))

		found := false
		for _, score := range scores {
			if score["name"] == "batch-score-1" {
				found = true
				break
			}
		}
		assert.True(t, found, "Batch-created score should exist")
	})
}

func TestBatchIngestValidation(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Empty events array fails", func(t *testing.T) {
		body := map[string]any{
			"events": []map[string]any{},
		}

		resp := ts.Request("POST", "/api/v1/events/batch", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Invalid event type returns error in result", func(t *testing.T) {
		body := map[string]any{
			"events": []map[string]any{
				{
					"type": "invalid_type",
					"body": map[string]any{"name": "test"},
				},
			},
		}

		resp := ts.Request("POST", "/api/v1/events/batch", body)
		defer resp.Body.Close()

		// Should still return 200 but with errors in the response
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, float64(0), data["processed"])
		errors := data["errors"].([]any)
		assert.NotEmpty(t, errors)
	})
}

func TestBatchIngestPartialFailure(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Partial failure with valid and invalid events", func(t *testing.T) {
		body := map[string]any{
			"events": []map[string]any{
				{
					"type": "trace",
					"body": map[string]any{
						"name":       "valid-trace",
						"project_id": ts.ProjectID,
					},
				},
				{
					"type": "trace",
					"body": map[string]any{
						"name":       "invalid-trace",
						"project_id": "nonexistent-project",
					},
				},
			},
		}

		resp := ts.Request("POST", "/api/v1/events/batch", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		// One should succeed, one should fail
		assert.Equal(t, float64(1), data["processed"])
		errors := data["errors"].([]any)
		assert.Len(t, errors, 1)
	})
}

func TestBatchIngestWithMultipleTraces(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Create multiple traces in single batch", func(t *testing.T) {
		body := map[string]any{
			"events": []map[string]any{
				{
					"type": "trace",
					"body": map[string]any{
						"name":       "multi-trace-1",
						"project_id": ts.ProjectID,
						"metadata":   map[string]any{"batch": true, "index": 1},
					},
				},
				{
					"type": "trace",
					"body": map[string]any{
						"name":       "multi-trace-2",
						"project_id": ts.ProjectID,
						"metadata":   map[string]any{"batch": true, "index": 2},
					},
				},
				{
					"type": "trace",
					"body": map[string]any{
						"name":       "multi-trace-3",
						"project_id": ts.ProjectID,
						"metadata":   map[string]any{"batch": true, "index": 3},
					},
				},
			},
		}

		resp := ts.Request("POST", "/api/v1/events/batch", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, float64(3), data["processed"])
	})
}
