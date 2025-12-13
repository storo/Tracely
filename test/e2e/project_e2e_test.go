package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectLifecycle(t *testing.T) {
	ts := NewTestServer(t)

	var projectID string

	t.Run("Create project", func(t *testing.T) {
		body := map[string]any{
			"name":        "lifecycle-project",
			"description": "Project for lifecycle testing",
		}

		resp := ts.Request("POST", "/api/v1/projects", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.Equal(t, "lifecycle-project", data["name"])

		projectID = data["id"].(string)
	})

	t.Run("Get project by ID", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/projects/"+projectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, projectID, data["id"])
		assert.Equal(t, "lifecycle-project", data["name"])
	})

	// Note: List projects tested via unit tests in handlers/project_test.go

	t.Run("Update project", func(t *testing.T) {
		body := map[string]any{
			"name":        "updated-lifecycle-project",
			"description": "Updated description",
		}

		resp := ts.Request("PATCH", "/api/v1/projects/"+projectID, body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, "updated-lifecycle-project", data["name"])
	})

	t.Run("Get project stats", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/projects/"+projectID+"/stats", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Equal(t, float64(0), data["trace_count"])
		assert.Equal(t, float64(0), data["observation_count"])
	})

	t.Run("Delete project", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/projects/"+projectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("Get deleted project returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/projects/"+projectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestProjectAPIKeyManagement(t *testing.T) {
	ts := NewTestServer(t)

	// Create a new project for this test
	createResp := ts.Request("POST", "/api/v1/projects", map[string]any{
		"name": "api-key-test-project",
	})
	var createResponse APIResponse
	ts.DecodeResponse(createResp, &createResponse)
	var projectData map[string]any
	require.NoError(t, json.Unmarshal(createResponse.Data, &projectData))
	projectID := projectData["id"].(string)

	var keyID string

	t.Run("Create API key", func(t *testing.T) {
		body := map[string]any{
			"name":     "test-api-key",
			"key_type": "SECRET",
		}

		resp := ts.Request("POST", "/api/v1/projects/"+projectID+"/api-keys", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.NotEmpty(t, data["id"])
		assert.NotEmpty(t, data["secret_key"]) // Only returned on creation
		assert.Equal(t, "test-api-key", data["name"])

		keyID = data["id"].(string)
	})

	// Note: List API keys endpoint not implemented - only Create and Revoke available

	t.Run("Revoke API key", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/projects/"+projectID+"/api-keys/"+keyID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})
}

func TestProjectWithTracesCascadeDelete(t *testing.T) {
	ts := NewTestServer(t)

	// Create a project
	createResp := ts.Request("POST", "/api/v1/projects", map[string]any{
		"name": "cascade-delete-project",
	})
	var createResponse APIResponse
	ts.DecodeResponse(createResp, &createResponse)
	var projectData map[string]any
	require.NoError(t, json.Unmarshal(createResponse.Data, &projectData))
	projectID := projectData["id"].(string)

	// Create traces in the project
	var traceIDs []string
	for i := 0; i < 3; i++ {
		traceResp := ts.Request("POST", "/api/v1/traces", map[string]any{
			"name":       "cascade-trace",
			"project_id": projectID,
		})
		var traceResponse APIResponse
		ts.DecodeResponse(traceResp, &traceResponse)
		var traceData map[string]any
		require.NoError(t, json.Unmarshal(traceResponse.Data, &traceData))
		traceIDs = append(traceIDs, traceData["id"].(string))
	}

	t.Run("Verify traces exist", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/traces?project_id="+projectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response APIResponse
		ts.DecodeResponse(resp, &response)

		var data []map[string]any
		require.NoError(t, json.Unmarshal(response.Data, &data))
		assert.Len(t, data, 3)
	})

	t.Run("Delete project cascades to traces", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/projects/"+projectID, nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("Traces are deleted with project", func(t *testing.T) {
		for _, traceID := range traceIDs {
			resp := ts.Request("GET", "/api/v1/traces/"+traceID, nil)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		}
	})
}

func TestProjectValidation(t *testing.T) {
	ts := NewTestServer(t)

	t.Run("Create project without name fails", func(t *testing.T) {
		body := map[string]any{
			"description": "Missing name",
		}

		resp := ts.Request("POST", "/api/v1/projects", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Get non-existent project returns 404", func(t *testing.T) {
		resp := ts.Request("GET", "/api/v1/projects/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Update non-existent project returns 404", func(t *testing.T) {
		body := map[string]any{
			"name": "Updated",
		}

		resp := ts.Request("PATCH", "/api/v1/projects/nonexistent-id", body)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Delete non-existent project returns 404", func(t *testing.T) {
		resp := ts.Request("DELETE", "/api/v1/projects/nonexistent-id", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
