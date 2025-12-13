package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/test/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestProjectHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(&domain.Project{
			ID:   "proj-123",
			Name: "test-project",
		}, nil)

	body := `{"name":"test-project"}`
	req := httptest.NewRequest("POST", "/api/v1/projects", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "proj-123", data["id"])
}

func TestProjectHandler_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "proj-123").
		Return(&domain.Project{ID: "proj-123", Name: "test"}, nil)

	req := httptest.NewRequest("GET", "/api/v1/projects/proj-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestProjectHandler_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "not-found").
		Return(nil, service.ErrProjectNotFound)

	req := httptest.NewRequest("GET", "/api/v1/projects/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_CreateAPIKey_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		CreateAPIKey(gomock.Any(), "proj-123", gomock.Any()).
		Return(&domain.APIKey{
			ID:        "key-123",
			Name:      "test-key",
			PublicKey: "sk_secret",
			KeyType:   domain.APIKeyTypeSecret,
		}, nil)

	body := `{"name":"test-key","key_type":"SECRET"}`
	req := httptest.NewRequest("POST", "/api/v1/projects/proj-123/api-keys", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.CreateAPIKey(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "key-123", data["id"])
	assert.Equal(t, "sk_secret", data["secret_key"]) // Only returned once on creation
}

func TestProjectHandler_RevokeAPIKey_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		RevokeAPIKey(gomock.Any(), "proj-123", "key-123").
		Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/projects/proj-123/api-keys/key-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	rctx.URLParams.Add("keyId", "key-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.RevokeAPIKey(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestProjectHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "proj-123").
		Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/projects/proj-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestProjectHandler_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "not-found").
		Return(service.ErrProjectNotFound)

	req := httptest.NewRequest("DELETE", "/api/v1/projects/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_Create_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/projects", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProjectHandler_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(&service.ListResult[*domain.Project]{
			Items: []*domain.Project{
				{ID: "proj-1", Name: "Project One"},
				{ID: "proj-2", Name: "Project Two"},
			},
			TotalCount: 2,
			Limit:      20,
			Offset:     0,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/projects", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].([]any)
	assert.Len(t, data, 2)
}

func TestProjectHandler_List_WithFilters(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, input service.ProjectListInput) (*service.ListResult[*domain.Project], error) {
			assert.NotNil(t, input.Name)
			assert.Equal(t, "test", *input.Name)
			return &service.ListResult[*domain.Project]{
				Items:      []*domain.Project{},
				TotalCount: 0,
				Limit:      20,
				Offset:     0,
			}, nil
		})

	req := httptest.NewRequest("GET", "/api/v1/projects?name=test", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestProjectHandler_List_WithPagination(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, input service.ProjectListInput) (*service.ListResult[*domain.Project], error) {
			assert.Equal(t, 10, input.Limit)
			assert.Equal(t, 20, input.Offset)
			return &service.ListResult[*domain.Project]{
				Items:      []*domain.Project{},
				TotalCount: 100,
				Limit:      10,
				Offset:     20,
			}, nil
		})

	req := httptest.NewRequest("GET", "/api/v1/projects?limit=10&offset=20", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	meta := response["meta"].(map[string]any)
	assert.Equal(t, float64(100), meta["total"])
	assert.Equal(t, float64(10), meta["limit"])
	assert.Equal(t, float64(20), meta["offset"])
}

func TestProjectHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "proj-123", gomock.Any()).
		Return(&domain.Project{
			ID:   "proj-123",
			Name: "Updated Project",
		}, nil)

	body := `{"name":"Updated Project"}`
	req := httptest.NewRequest("PATCH", "/api/v1/projects/proj-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "Updated Project", data["name"])
}

func TestProjectHandler_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "not-found", gomock.Any()).
		Return(nil, service.ErrProjectNotFound)

	body := `{"name":"Updated Project"}`
	req := httptest.NewRequest("PATCH", "/api/v1/projects/not-found", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_Update_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("PATCH", "/api/v1/projects/proj-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProjectHandler_GetStats_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		GetStats(gomock.Any(), "proj-123").
		Return(&service.ProjectStats{
			TraceCount:       100,
			ObservationCount: 500,
			ErrorCount:       5,
			ErrorRate:        0.05,
			AvgDurationMs:    150.5,
			TokensUsed:       10000,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/projects/proj-123/stats", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetStats(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, float64(100), data["trace_count"])
	assert.Equal(t, float64(500), data["observation_count"])
	assert.Equal(t, float64(5), data["error_count"])
}

func TestProjectHandler_GetStats_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		GetStats(gomock.Any(), "not-found").
		Return(nil, service.ErrProjectNotFound)

	req := httptest.NewRequest("GET", "/api/v1/projects/not-found/stats", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetStats(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_CreateAPIKey_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/projects/proj-123/api-keys", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.CreateAPIKey(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestProjectHandler_CreateAPIKey_ProjectNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		CreateAPIKey(gomock.Any(), "not-found", gomock.Any()).
		Return(nil, service.ErrProjectNotFound)

	body := `{"name":"test-key","key_type":"SECRET"}`
	req := httptest.NewRequest("POST", "/api/v1/projects/not-found/api-keys", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.CreateAPIKey(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_RevokeAPIKey_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		RevokeAPIKey(gomock.Any(), "proj-123", "not-found").
		Return(service.ErrAPIKeyNotFound)

	req := httptest.NewRequest("DELETE", "/api/v1/projects/proj-123/api-keys/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	rctx.URLParams.Add("keyId", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.RevokeAPIKey(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestProjectHandler_GetByID_WithAllOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	description := "A test project for LLM observability"

	mockService.EXPECT().
		GetByID(gomock.Any(), "proj-123").
		Return(&domain.Project{
			ID:          "proj-123",
			Name:        "Test Project",
			Description: &description,
			Settings: map[string]any{
				"retention_days":  30,
				"sampling_rate":   0.1,
				"alerting":        true,
				"custom_labels":   []string{"production", "llm"},
			},
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/projects/proj-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)

	// Verify all optional fields are present
	assert.Equal(t, "proj-123", data["id"])
	assert.Equal(t, "Test Project", data["name"])
	assert.Equal(t, "A test project for LLM observability", data["description"])
	assert.NotNil(t, data["settings"])

	settings := data["settings"].(map[string]any)
	assert.Equal(t, float64(30), settings["retention_days"])
	assert.Equal(t, 0.1, settings["sampling_rate"])
	assert.Equal(t, true, settings["alerting"])
}

func TestProjectHandler_List_WithOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	desc1 := "Production project"
	desc2 := "Staging project"

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(&service.ListResult[*domain.Project]{
			Items: []*domain.Project{
				{
					ID:          "proj-1",
					Name:        "Production",
					Description: &desc1,
					Settings:    map[string]any{"env": "production"},
				},
				{
					ID:          "proj-2",
					Name:        "Staging",
					Description: &desc2,
					Settings:    map[string]any{"env": "staging"},
				},
			},
			TotalCount: 2,
			Limit:      20,
			Offset:     0,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/projects", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].([]any)
	assert.Len(t, data, 2)

	// Check first project has description and settings
	proj1 := data[0].(map[string]any)
	assert.Equal(t, "proj-1", proj1["id"])
	assert.Equal(t, "Production project", proj1["description"])
	settings1 := proj1["settings"].(map[string]any)
	assert.Equal(t, "production", settings1["env"])

	// Check second project has description and settings
	proj2 := data[1].(map[string]any)
	assert.Equal(t, "proj-2", proj2["id"])
	assert.Equal(t, "Staging project", proj2["description"])
	settings2 := proj2["settings"].(map[string]any)
	assert.Equal(t, "staging", settings2["env"])
}

func TestProjectHandler_CreateAPIKey_PublicKeyType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	mockService.EXPECT().
		CreateAPIKey(gomock.Any(), "proj-123", gomock.Any()).
		Return(&domain.APIKey{
			ID:        "key-123",
			Name:      "public-key",
			PublicKey: "pk_public",
			KeyType:   domain.APIKeyTypePublic,
		}, nil)

	body := `{"name":"public-key","key_type":"PUBLIC"}`
	req := httptest.NewRequest("POST", "/api/v1/projects/proj-123/api-keys", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "proj-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.CreateAPIKey(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "key-123", data["id"])
	// For PUBLIC key type, secret_key should NOT be present
	_, hasSecretKey := data["secret_key"]
	assert.False(t, hasSecretKey, "secret_key should not be returned for PUBLIC key type")
}

func TestProjectHandler_List_InvalidPaginationParams(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	// Test with invalid limit and offset (should use defaults)
	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, input service.ProjectListInput) (*service.ListResult[*domain.Project], error) {
			// Should use default values when invalid
			assert.Equal(t, 20, input.Limit)  // default
			assert.Equal(t, 0, input.Offset)  // default
			return &service.ListResult[*domain.Project]{
				Items:      []*domain.Project{},
				TotalCount: 0,
				Limit:      20,
				Offset:     0,
			}, nil
		})

	req := httptest.NewRequest("GET", "/api/v1/projects?limit=invalid&offset=bad", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestProjectHandler_List_NegativePaginationParams(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockProjectService(ctrl)
	handler := NewProjectHandler(mockService)

	// Test with negative limit (should use default)
	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, input service.ProjectListInput) (*service.ListResult[*domain.Project], error) {
			// Negative limit should be ignored, uses default
			assert.Equal(t, 20, input.Limit)
			// Negative offset should be ignored, uses default
			assert.Equal(t, 0, input.Offset)
			return &service.ListResult[*domain.Project]{
				Items:      []*domain.Project{},
				TotalCount: 0,
				Limit:      20,
				Offset:     0,
			}, nil
		})

	req := httptest.NewRequest("GET", "/api/v1/projects?limit=-5&offset=-10", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
