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

func TestGraphHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(&domain.GraphExecution{
			ID:        "graph-123",
			TraceID:   "trace-123",
			GraphName: "test-graph",
		}, nil)

	body := `{"trace_id":"trace-123","graph_name":"test-graph","thread_id":"thread-1"}`
	req := httptest.NewRequest("POST", "/api/v1/graph-executions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestGraphHandler_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "graph-123").
		Return(&domain.GraphExecution{ID: "graph-123", GraphName: "test"}, nil)

	req := httptest.NewRequest("GET", "/api/v1/graph-executions/graph-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGraphHandler_GetByTraceID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return(&domain.GraphExecution{ID: "graph-123", TraceID: "trace-123"}, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces/trace-123/graph", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("traceId", "trace-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByTraceID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGraphHandler_SaveCheckpoint_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		SaveCheckpoint(gomock.Any(), "graph-123", gomock.Any()).
		Return(&domain.Checkpoint{ID: "cp-123"}, nil)

	body := `{"thread_id":"thread-1","step_number":1,"state":{}}`
	req := httptest.NewRequest("POST", "/api/v1/graph-executions/graph-123/checkpoints", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.SaveCheckpoint(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "cp-123", data["id"])
}

func TestGraphHandler_AddNodeExecution_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		AddNodeExecution(gomock.Any(), "graph-123", gomock.Any()).
		Return(&domain.NodeExecution{ID: "node-123", NodeName: "test-node"}, nil)

	body := `{"node_name":"test-node"}`
	req := httptest.NewRequest("POST", "/api/v1/graph-executions/graph-123/nodes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.AddNodeExecution(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestGraphHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "graph-123").
		Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/graph-executions/graph-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestGraphHandler_List_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(&service.ListResult[*domain.GraphExecution]{
			Items: []*domain.GraphExecution{
				{ID: "graph-1", GraphName: "graph-one"},
				{ID: "graph-2", GraphName: "graph-two"},
			},
			TotalCount: 2,
			Limit:      50,
			Offset:     0,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/graph-executions", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].([]any)
	assert.Len(t, data, 2)
}

func TestGraphHandler_List_WithFilters(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(&service.ListResult[*domain.GraphExecution]{
			Items:      []*domain.GraphExecution{},
			TotalCount: 0,
			Limit:      50,
			Offset:     0,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/graph-executions?project_id=proj-1&graph_name=test&has_error=true", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGraphHandler_List_WithPagination(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(&service.ListResult[*domain.GraphExecution]{
			Items:      []*domain.GraphExecution{},
			TotalCount: 100,
			Limit:      10,
			Offset:     20,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/graph-executions?limit=10&offset=20", nil)
	w := httptest.NewRecorder()

	handler.List(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	meta := response["meta"].(map[string]any)
	assert.Equal(t, float64(100), meta["total"])
}

func TestGraphHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "graph-123", gomock.Any()).
		Return(&domain.GraphExecution{
			ID:        "graph-123",
			GraphName: "test-graph",
		}, nil)

	body := `{"final_state":{"result":"done"}}`
	req := httptest.NewRequest("PATCH", "/api/v1/graph-executions/graph-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGraphHandler_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "graph-999", gomock.Any()).
		Return(nil, service.ErrGraphExecutionNotFound)

	body := `{"final_state":{"result":"done"}}`
	req := httptest.NewRequest("PATCH", "/api/v1/graph-executions/graph-999", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-999")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGraphHandler_Update_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("PATCH", "/api/v1/graph-executions/graph-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGraphHandler_Create_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/graph-executions", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGraphHandler_GetByID_WithAllOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	now := time.Now().UTC()
	errorMsg := "execution failed"
	mockService.EXPECT().
		GetByID(gomock.Any(), "graph-123").
		Return(&domain.GraphExecution{
			ID:              "graph-123",
			TraceID:         "trace-123",
			GraphName:       "test-graph",
			ThreadID:        "thread-1",
			GraphDefinition: map[string]any{"nodes": []string{"a", "b"}},
			InitialState:    map[string]any{"input": "hello"},
			FinalState:      map[string]any{"output": "world"},
			EndedAt:         &now,
			Error:           &errorMsg,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/graph-executions/graph-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "graph-123", data["id"])
	assert.NotNil(t, data["graph_definition"])
	assert.NotNil(t, data["initial_state"])
	assert.NotNil(t, data["final_state"])
	assert.NotNil(t, data["ended_at"])
	assert.Equal(t, "execution failed", data["error"])
}

func TestGraphHandler_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "not-found").
		Return(nil, service.ErrGraphExecutionNotFound)

	req := httptest.NewRequest("GET", "/api/v1/graph-executions/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGraphHandler_GetByTraceID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		GetByTraceID(gomock.Any(), "not-found").
		Return(nil, service.ErrGraphExecutionNotFound)

	req := httptest.NewRequest("GET", "/api/v1/traces/not-found/graph", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("traceId", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByTraceID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGraphHandler_SaveCheckpoint_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/graph-executions/graph-123/checkpoints", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.SaveCheckpoint(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGraphHandler_AddNodeExecution_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/graph-executions/graph-123/nodes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "graph-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.AddNodeExecution(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGraphHandler_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockGraphService(ctrl)
	handler := NewGraphHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "not-found").
		Return(service.ErrGraphExecutionNotFound)

	req := httptest.NewRequest("DELETE", "/api/v1/graph-executions/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
