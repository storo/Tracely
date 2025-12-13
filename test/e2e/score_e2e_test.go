package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScoreLifecycle(t *testing.T) {
	ts := NewTestServer(t)

	// Create a trace first
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "score-lifecycle-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	var scoreID string

	t.Run("Create score", func(t *testing.T) {
		body := map[string]any{
			"trace_id": traceID,
			"name":     "accuracy",
			"value":    0.95,
			"source":   "EVAL",
			"comment":  "High accuracy score",
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, "accuracy", data["name"])
		assert.Equal(t, traceID, data["trace_id"])

		scoreID = data["id"].(string)
	})

	t.Run("Get score by ID", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/scores/"+scoreID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, scoreID, data["id"])
		assert.Equal(t, "accuracy", data["name"])
	})

	t.Run("Update score", func(t *testing.T) {
		body := map[string]any{
			"value":   0.98,
			"comment": "Updated score after review",
		}

		resp := ts.Request("PATCH", "/api/v1/scores/"+scoreID, body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "Updated score after review", data["comment"])
	})

	t.Run("Get scores by trace", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID+"/scores", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.GreaterOrEqual(t, len(data), 1)
	})

	t.Run("Delete score", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/scores/"+scoreID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("Get deleted score returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/scores/"+scoreID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestScoreWithObservation(t *testing.T) {
	ts := NewTestServer(t)

	// Create a trace
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "score-observation-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	// Create an observation
	obsResp := ts.Request("POST", "/api/v1/observations", map[string]any{
		"trace_id": traceID,
		"name":     "llm-call",
		"type":     "GENERATION",
	})
	var obsResponse APIResponse
	ts.DecodeResponse(obsResp, &obsResponse)
	var obsData map[string]any
	require.NoError(t, json.Unmarshal(obsResponse.Data, &obsData))
	obsID := obsData["id"].(string)

	t.Run("Create score for observation", func(t *testing.T) {
		body := map[string]any{
			"trace_id":       traceID,
			"observation_id": obsID,
			"name":           "relevance",
			"value":          0.87,
			"source":         "ANNOTATION",
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, obsID, data["observation_id"])
		assert.Equal(t, "relevance", data["name"])
	})

	t.Run("Multiple scores on same observation", func(t *testing.T) {
		// Create a second score
		body := map[string]any{
			"trace_id":       traceID,
			"observation_id": obsID,
			"name":           "fluency",
			"value":          0.92,
			"source":         "ANNOTATION",
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("Get all scores by trace includes observation scores", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces/"+traceID+"/scores", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Len(t, data, 2) // relevance + fluency
	})
}

func TestScoreTypes(t *testing.T) {
	ts := NewTestServer(t)

	// Create a trace
	traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
		"name":       "score-types-trace",
		"project_id": ts.ProjectID,
	})
	var traceResponse APIResponse
	ts.DecodeResponse(traceResp, &traceResponse)
	var traceData map[string]any
	require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
	traceID := traceData["id"].(string)

	t.Run("Create numeric score", func(t *testing.T) {
		body := map[string]any{
			"trace_id":   traceID,
			"name":       "latency",
			"value":      1.234,
			"value_type": "NUMERIC",
			"source":     "API",
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "NUMERIC", data["value_type"])
	})

	t.Run("Create boolean score", func(t *testing.T) {
		body := map[string]any{
			"trace_id":   traceID,
			"name":       "is_helpful",
			"value":      true,
			"value_type": "BOOLEAN",
			"source":     "ANNOTATION",
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "BOOLEAN", data["value_type"])
	})

	t.Run("Create categorical score", func(t *testing.T) {
		body := map[string]any{
			"trace_id":   traceID,
			"name":       "sentiment",
			"value":      "positive",
			"value_type": "CATEGORICAL",
			"source":     "EVAL",
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "CATEGORICAL", data["value_type"])
		assert.Equal(t, "positive", data["value"])
	})
}

func TestScoreValidation(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Create score without name fails", func(t *testing.T) {
		body := map[string]any{
			"trace_id": "some-trace",
			"value":    0.5,
		}

		resp := ts.Request("POST", "/api/v1/scores", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get non-existent score returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/scores/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Update non-existent score returns 404", func(t *testing.T) {
		body := map[string]any{
			"value": 0.99,
		}

		resp := ts.Request("PATCH", "/api/v1/scores/nonexistent-id", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Delete non-existent score returns 404", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/scores/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
