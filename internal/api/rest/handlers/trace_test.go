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

func TestTraceHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	now := time.Now()
	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, input service.CreateTraceInput) (*domain.Trace, error) {
			return &domain.Trace{
				ID:        "trace-123",
				ProjectID: input.ProjectID,
				Name:      input.Name,
				Status:    domain.TraceStatusRunning,
				StartedAt: now,
			}, nil
		})

	body := `{"project_id":"proj-123","name":"test-trace"}`
	req := httptest.NewRequest("POST", "/api/v1/traces", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data, ok := response["data"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "trace-123", data["id"])
	assert.Equal(t, "test-trace", data["name"])
}

func TestTraceHandler_Create_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/traces", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "BAD_REQUEST")
}

func TestTraceHandler_Create_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(nil, service.ErrNameRequired)

	body := `{"project_id":"proj-123"}`
	req := httptest.NewRequest("POST", "/api/v1/traces", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestTraceHandler_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	trace := &domain.Trace{
		ID:        "trace-123",
		ProjectID: "proj-123",
		Name:      "test-trace",
		Status:    domain.TraceStatusCompleted,
	}

	mockService.EXPECT().
		GetByID(gomock.Any(), "trace-123").
		Return(trace, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces/trace-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "trace-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data, ok := response["data"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "trace-123", data["id"])
}

func TestTraceHandler_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "not-found").
		Return(nil, service.ErrTraceNotFound)

	req := httptest.NewRequest("GET", "/api/v1/traces/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "NOT_FOUND")
}

func TestTraceHandler_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	traces := []*domain.Trace{
		{ID: "trace-1", Name: "trace1"},
		{ID: "trace-2", Name: "trace2"},
	}

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(&service.ListResult[*domain.Trace]{
			Items:      traces,
			TotalCount: 2,
			Limit:      50,
			Offset:     0,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces?project_id=proj-123", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data, ok := response["data"].([]any)
	require.True(t, ok)
	assert.Len(t, data, 2)

	meta, ok := response["meta"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(2), meta["total"])
}

func TestTraceHandler_List_WithPagination(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, input service.TraceListInput) (*service.ListResult[*domain.Trace], error) {
			assert.Equal(t, 10, input.Limit)
			assert.Equal(t, 20, input.Offset)
			return &service.ListResult[*domain.Trace]{
				Items:      []*domain.Trace{},
				TotalCount: 100,
				Limit:      10,
				Offset:     20,
			}, nil
		})

	req := httptest.NewRequest("GET", "/api/v1/traces?limit=10&offset=20", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTraceHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	updatedTrace := &domain.Trace{
		ID:     "trace-123",
		Name:   "updated-trace",
		Status: domain.TraceStatusCompleted,
	}

	mockService.EXPECT().
		Update(gomock.Any(), "trace-123", gomock.Any()).
		Return(updatedTrace, nil)

	body := `{"name":"updated-trace","status":"COMPLETED"}`
	req := httptest.NewRequest("PATCH", "/api/v1/traces/trace-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "trace-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	data, ok := response["data"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "updated-trace", data["name"])
}

func TestTraceHandler_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "not-found", gomock.Any()).
		Return(nil, service.ErrTraceNotFound)

	body := `{"name":"updated-trace"}`
	req := httptest.NewRequest("PATCH", "/api/v1/traces/not-found", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTraceHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "trace-123").
		Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/traces/trace-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "trace-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestTraceHandler_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockTraceService(ctrl)
	handler := NewTraceHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "not-found").
		Return(service.ErrTraceNotFound)

	req := httptest.NewRequest("DELETE", "/api/v1/traces/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
