package rest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSON(t *testing.T) {
	t.Run("sets content type header", func(t *testing.T) {
		w := httptest.NewRecorder()
		JSON(w, http.StatusOK, map[string]string{"key": "value"})

		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	})

	t.Run("sets status code", func(t *testing.T) {
		w := httptest.NewRecorder()
		JSON(w, http.StatusCreated, nil)

		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("encodes data as JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		data := map[string]string{"hello": "world"}
		JSON(w, http.StatusOK, data)

		var result map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &result)
		require.NoError(t, err)
		assert.Equal(t, "world", result["hello"])
	})

	t.Run("handles nil data", func(t *testing.T) {
		w := httptest.NewRecorder()
		JSON(w, http.StatusOK, nil)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Empty(t, w.Body.String())
	})
}

func TestSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"name": "test"}
	Success(w, data)

	assert.Equal(t, http.StatusOK, w.Code)

	var response Response
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	responseData, ok := response.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "test", responseData["name"])
}

func TestCreated(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"id": "123"}
	Created(w, data)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response Response
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	responseData, ok := response.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "123", responseData["id"])
}

func TestSuccessWithMeta(t *testing.T) {
	w := httptest.NewRecorder()
	data := []string{"item1", "item2"}
	SuccessWithMeta(w, data, 100, 10, 0)

	assert.Equal(t, http.StatusOK, w.Code)

	var response Response
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotNil(t, response.Meta)
	assert.Equal(t, int64(100), response.Meta.Total)
	assert.Equal(t, 10, response.Meta.Limit)
	assert.Equal(t, 0, response.Meta.Offset)
}

func TestNoContent(t *testing.T) {
	w := httptest.NewRecorder()
	NoContent(w)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, w.Body.String())
}

func TestError(t *testing.T) {
	w := httptest.NewRecorder()
	Error(w, http.StatusTeapot, "TEAPOT", "I'm a teapot")

	assert.Equal(t, http.StatusTeapot, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "TEAPOT", response.Error.Code)
	assert.Equal(t, "I'm a teapot", response.Error.Message)
}

func TestBadRequest(t *testing.T) {
	w := httptest.NewRecorder()
	BadRequest(w, "Invalid input")

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, CodeBadRequest, response.Error.Code)
	assert.Equal(t, "Invalid input", response.Error.Message)
}

func TestValidationError(t *testing.T) {
	w := httptest.NewRecorder()
	ValidationError(w, "Field required")

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, CodeValidationError, response.Error.Code)
}

func TestNotFound(t *testing.T) {
	w := httptest.NewRecorder()
	NotFound(w, "Resource not found")

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, CodeNotFound, response.Error.Code)
}

func TestUnauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	Unauthorized(w, "Invalid token")

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, CodeUnauthorized, response.Error.Code)
}

func TestInternalError(t *testing.T) {
	w := httptest.NewRecorder()
	InternalError(w, "Something went wrong")

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, CodeInternalError, response.Error.Code)
}

func TestDecodeJSON(t *testing.T) {
	t.Run("decodes valid JSON", func(t *testing.T) {
		body := `{"name":"test","value":123}`
		req := httptest.NewRequest("POST", "/", bytes.NewBufferString(body))

		var result struct {
			Name  string `json:"name"`
			Value int    `json:"value"`
		}
		err := DecodeJSON(req, &result)

		require.NoError(t, err)
		assert.Equal(t, "test", result.Name)
		assert.Equal(t, 123, result.Value)
	})

	t.Run("returns error for invalid JSON", func(t *testing.T) {
		body := `{invalid json}`
		req := httptest.NewRequest("POST", "/", bytes.NewBufferString(body))

		var result map[string]any
		err := DecodeJSON(req, &result)

		assert.Error(t, err)
	})
}
