package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/test/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestIngestionHandler_BatchIngest_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockIngestionService(ctrl)
	handler := NewIngestionHandler(mockService)

	mockService.EXPECT().
		BatchIngest(gomock.Any(), gomock.Any()).
		Return(&service.BatchIngestResult{
			Processed: 3,
			Errors:    []string{},
		}, nil)

	body := `{
		"events": [
			{"type": "trace", "body": {"name": "test-trace", "project_id": "proj-1"}},
			{"type": "observation", "body": {"trace_id": "t1", "name": "test-obs", "type": "SPAN"}},
			{"type": "score", "body": {"trace_id": "t1", "name": "accuracy", "value": 0.95}}
		]
	}`
	req := httptest.NewRequest("POST", "/api/v1/events/batch", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.BatchIngest(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, float64(3), data["processed"])
}

func TestIngestionHandler_BatchIngest_EmptyEvents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockIngestionService(ctrl)
	handler := NewIngestionHandler(mockService)

	// Service should NOT be called when events is empty
	body := `{"events": []}`
	req := httptest.NewRequest("POST", "/api/v1/events/batch", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.BatchIngest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	errObj := response["error"].(map[string]any)
	assert.Contains(t, errObj["message"], "empty")
}

func TestIngestionHandler_BatchIngest_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockIngestionService(ctrl)
	handler := NewIngestionHandler(mockService)

	// Service should NOT be called for invalid JSON
	body := `{invalid json}`
	req := httptest.NewRequest("POST", "/api/v1/events/batch", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.BatchIngest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestIngestionHandler_BatchIngest_MixedEventTypes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockIngestionService(ctrl)
	handler := NewIngestionHandler(mockService)

	// Verify that mixed events are passed to service correctly
	mockService.EXPECT().
		BatchIngest(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx any, input service.BatchIngestInput) (*service.BatchIngestResult, error) {
			// Verify we received 5 events of mixed types
			assert.Len(t, input.Events, 5)
			return &service.BatchIngestResult{
				Processed: 5,
				Errors:    []string{},
			}, nil
		})

	body := `{
		"events": [
			{"type": "trace", "body": {"name": "t1", "project_id": "p1"}},
			{"type": "trace", "body": {"name": "t2", "project_id": "p1"}},
			{"type": "observation", "body": {"trace_id": "t1", "name": "o1", "type": "SPAN"}},
			{"type": "observation", "body": {"trace_id": "t2", "name": "o2", "type": "GENERATION"}},
			{"type": "score", "body": {"trace_id": "t1", "name": "s1", "value": 1.0}}
		]
	}`
	req := httptest.NewRequest("POST", "/api/v1/events/batch", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.BatchIngest(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestIngestionHandler_BatchIngest_ExceedsLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockIngestionService(ctrl)
	handler := NewIngestionHandler(mockService)

	// Service should NOT be called when batch exceeds limit
	// Create a batch with 1001 events (exceeds 1000 limit)
	events := make([]string, 1001)
	for i := 0; i < 1001; i++ {
		events[i] = `{"type": "trace", "body": {"name": "test", "project_id": "p1"}}`
	}
	body := `{"events": [` + strings.Join(events, ",") + `]}`

	req := httptest.NewRequest("POST", "/api/v1/events/batch", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.BatchIngest(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	errObj := response["error"].(map[string]any)
	assert.Contains(t, errObj["message"], "1000")
}

func TestIngestionHandler_BatchIngest_WithErrors(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mocks.NewMockIngestionService(ctrl)
	handler := NewIngestionHandler(mockService)

	// Service returns partial success with some errors
	mockService.EXPECT().
		BatchIngest(gomock.Any(), gomock.Any()).
		Return(&service.BatchIngestResult{
			Processed: 2,
			Errors:    []string{"event[1]: invalid event type 'unknown'"},
		}, nil)

	body := `{
		"events": [
			{"type": "trace", "body": {"name": "test", "project_id": "p1"}},
			{"type": "unknown", "body": {}},
			{"type": "score", "body": {"trace_id": "t1", "name": "s1", "value": 0.5}}
		]
	}`
	req := httptest.NewRequest("POST", "/api/v1/events/batch", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.BatchIngest(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	data := response["data"].(map[string]any)
	assert.Equal(t, float64(2), data["processed"])
	errors := data["errors"].([]any)
	assert.Len(t, errors, 1)
}
