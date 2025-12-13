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

func TestScoreHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	traceID := "trace-123"
	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(&domain.Score{
			ID:      "score-123",
			TraceID: &traceID,
			Name:    "accuracy",
		}, nil)

	body := `{"trace_id":"trace-123","name":"accuracy","value":0.95}`
	req := httptest.NewRequest("POST", "/api/v1/scores", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestScoreHandler_GetByID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "score-123").
		Return(&domain.Score{ID: "score-123", Name: "test"}, nil)

	req := httptest.NewRequest("GET", "/api/v1/scores/score-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "score-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestScoreHandler_GetByTraceID_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return([]*domain.Score{{ID: "score-1"}, {ID: "score-2"}}, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces/trace-123/scores", nil)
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

func TestScoreHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "score-123").
		Return(nil)

	req := httptest.NewRequest("DELETE", "/api/v1/scores/score-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "score-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestScoreHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "score-123", gomock.Any()).
		Return(&domain.Score{
			ID:    "score-123",
			Name:  "accuracy",
			Value: 0.98,
		}, nil)

	body := `{"value":0.98,"comment":"updated value"}`
	req := httptest.NewRequest("PATCH", "/api/v1/scores/score-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "score-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, "score-123", data["id"])
}

func TestScoreHandler_Update_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		Update(gomock.Any(), "score-999", gomock.Any()).
		Return(nil, service.ErrScoreNotFound)

	body := `{"value":0.5}`
	req := httptest.NewRequest("PATCH", "/api/v1/scores/score-999", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "score-999")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestScoreHandler_Update_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("PATCH", "/api/v1/scores/score-123", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "score-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Update(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScoreHandler_Create_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/scores", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Create(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestScoreHandler_GetByID_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		GetByID(gomock.Any(), "not-found").
		Return(nil, service.ErrScoreNotFound)

	req := httptest.NewRequest("GET", "/api/v1/scores/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestScoreHandler_Delete_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	mockService.EXPECT().
		Delete(gomock.Any(), "not-found").
		Return(service.ErrScoreNotFound)

	req := httptest.NewRequest("DELETE", "/api/v1/scores/not-found", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "not-found")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.Delete(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestScoreHandler_GetByID_WithAllOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	traceID := "trace-123"
	observationID := "obs-456"
	comment := "Great accuracy score"

	mockService.EXPECT().
		GetByID(gomock.Any(), "score-123").
		Return(&domain.Score{
			ID:            "score-123",
			TraceID:       &traceID,
			ObservationID: &observationID,
			Name:          "accuracy",
			Value:         0.95,
			ValueType:     domain.ScoreValueTypeNumeric,
			Source:        domain.ScoreSourceAPI,
			Comment:       &comment,
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/scores/score-123", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", "score-123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w := httptest.NewRecorder()

	handler.GetByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)

	// Verify all optional fields are present
	assert.Equal(t, "score-123", data["id"])
	assert.Equal(t, "accuracy", data["name"])
	assert.Equal(t, "trace-123", data["trace_id"])
	assert.Equal(t, "obs-456", data["observation_id"])
	assert.Equal(t, 0.95, data["value"])
	assert.Equal(t, string(domain.ScoreValueTypeNumeric), data["value_type"])
	assert.Equal(t, string(domain.ScoreSourceAPI), data["source"])
	assert.Equal(t, "Great accuracy score", data["comment"])
}

func TestScoreHandler_GetByTraceID_WithOptionalFields(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockScoreService(ctrl)
	handler := NewScoreHandler(mockService)

	traceID := "trace-123"
	observationID := "obs-123"
	comment1 := "Good"
	comment2 := "Needs improvement"

	mockService.EXPECT().
		GetByTraceID(gomock.Any(), "trace-123").
		Return([]*domain.Score{
			{
				ID:        "score-1",
				TraceID:   &traceID,
				Name:      "accuracy",
				Value:     0.95,
				ValueType: domain.ScoreValueTypeNumeric,
				Source:    domain.ScoreSourceAPI,
				Comment:   &comment1,
			},
			{
				ID:            "score-2",
				TraceID:       &traceID,
				ObservationID: &observationID,
				Name:          "relevance",
				Value:         "high",
				ValueType:     domain.ScoreValueTypeCategorical,
				Source:        domain.ScoreSourceAnnotation,
				Comment:       &comment2,
			},
		}, nil)

	req := httptest.NewRequest("GET", "/api/v1/traces/trace-123/scores", nil)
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

	// Check first score has value, value_type, source, comment
	score1 := data[0].(map[string]any)
	assert.Equal(t, "trace-123", score1["trace_id"])
	assert.Equal(t, 0.95, score1["value"])
	assert.Equal(t, string(domain.ScoreValueTypeNumeric), score1["value_type"])
	assert.Equal(t, string(domain.ScoreSourceAPI), score1["source"])
	assert.Equal(t, "Good", score1["comment"])

	// Check second score has observation_id
	score2 := data[1].(map[string]any)
	assert.Equal(t, "obs-123", score2["observation_id"])
	assert.Equal(t, string(domain.ScoreValueTypeCategorical), score2["value_type"])
	assert.Equal(t, string(domain.ScoreSourceAnnotation), score2["source"])
}
