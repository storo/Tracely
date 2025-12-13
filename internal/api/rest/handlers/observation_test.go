package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/test/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestObservationHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(&domain.Observation{
			ID:      "obs-123",
			TraceID: "trace-123",
			Name:    "test-observation",
			Type:    domain.ObservationTypeSpan,
		}, nil)

	body := `{"trace_id":"trace-123","name":"test-observation","type":"SPAN"}`
	req := httptest.NewRequest("POST", "/api/v1/observations", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "obs-123", data["id"])
}

func TestObservationHandler_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "obs-123").
		Return(&domain.Observation{ID: "obs-123", Name: "test"}, nil)

	req := httptest.NewRequest("GET", "/api/v1/observations/obs-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "obs-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestObservationHandler_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "not-found").
		Return(nil, service.ErrObservationNotFound)

	req := httptest.NewRequest("GET", "/api/v1/observations/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestObservationHandler_GetByTraceID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return([]*domain.Observation{
			{ID: "obs-1", TraceID: "trace-123"},
			{ID: "obs-2", TraceID: "trace-123"},
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces/trace-123/observations", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("traceId", "trace-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByTraceID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].([]any)
	assert.Len(t, data, 2)
}

func TestObservationHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "obs-123", gomock.Any()).
		Return(&domain.Observation{ID: "obs-123", Name: "updated"}, nil)

	body := `{"name":"updated"}`
	req := httptest.NewRequest("PATCH", "/api/v1/observations/obs-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "obs-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestObservationHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "obs-123").
		Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/observations/obs-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "obs-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestObservationHandler_Create_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/observations", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObservationHandler_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "not-found", gomock.Any()).
		Return(nil, service.ErrObservationNotFound)

	body := `{"name":"updated"}`
	req := httptest.NewRequest("PATCH", "/api/v1/observations/not-found", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestObservationHandler_Update_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("PATCH", "/api/v1/observations/obs-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "obs-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObservationHandler_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "not-found").
		Return(service.ErrObservationNotFound)

	req := httptest.NewRequest("DELETE", "/api/v1/observations/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestObservationHandler_GetByID_WithAllOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	parentID := "parent-123"
	startedAt := time.Now().UTC().Add(-1 * time.Hour)
	endedAt := time.Now().UTC()

	mockService.EXPECT().
		GetByID(gomock.Any(), "obs-123").
		Return(&domain.Observation{
			ID:        "obs-123",
			TraceID:   "trace-123",
			Name:      "test-observation",
			Type:      domain.ObservationTypeGeneration,
			ParentID:  &parentID,
			Level:     domain.ObservationLevelWarning,
			Input:     map[string]any{"prompt": "Hello"},
			Output:    map[string]any{"response": "World"},
			Metadata:  map[string]any{"model": "gpt-4"},
			StartedAt: startedAt,
			EndedAt:   &endedAt,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/observations/obs-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "obs-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)

	// Verify all optional fields are present
	assert.Equal(t, "obs-123", data["id"])
	assert.Equal(t, "trace-123", data["trace_id"])
	assert.Equal(t, "parent-123", data["parent_id"])
	assert.Equal(t, string(domain.ObservationLevelWarning), data["level"])
	assert.NotNil(t, data["input"])
	assert.NotNil(t, data["output"])
	assert.NotNil(t, data["metadata"])
	assert.NotNil(t, data["started_at"])
	assert.NotNil(t, data["ended_at"])
}

func TestObservationHandler_GetByTraceID_WithOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockObservationService(ctrl)
	handler := NewObservationHandler(mockService)

	parentID := "obs-1"
	startedAt := time.Now().UTC()
	endedAt := time.Now().UTC()

	mockService.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return([]*domain.Observation{
			{
				ID:        "obs-1",
				TraceID:   "trace-123",
				Name:      "root",
				Type:      domain.ObservationTypeSpan,
				Level:     domain.ObservationLevelInfo,
				Input:     map[string]any{"key": "value"},
				StartedAt: startedAt,
			},
			{
				ID:        "obs-2",
				TraceID:   "trace-123",
				ParentID:  &parentID,
				Name:      "child",
				Type:      domain.ObservationTypeGeneration,
				Output:    map[string]any{"result": "done"},
				Metadata:  map[string]any{"tokens": 100},
				StartedAt: startedAt,
				EndedAt:   &endedAt,
			},
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces/trace-123/observations", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("traceId", "trace-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByTraceID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].([]any)
	assert.Len(t, data, 2)

	// Check first observation has input and level
	obs1 := data[0].(map[string]any)
	assert.NotNil(t, obs1["input"])
	assert.Equal(t, string(domain.ObservationLevelInfo), obs1["level"])

	// Check second observation has parent_id, output, metadata, ended_at
	obs2 := data[1].(map[string]any)
	assert.Equal(t, "obs-1", obs2["parent_id"])
	assert.NotNil(t, obs2["output"])
	assert.NotNil(t, obs2["metadata"])
	assert.NotNil(t, obs2["ended_at"])
}
