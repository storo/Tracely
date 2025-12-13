package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestLogging_LogsRequestMethod(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "GET")
}

func TestLogging_LogsRequestPath(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("POST", "/api/v1/traces", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "/api/v1/traces")
}

func TestLogging_LogsStatusCode(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("POST", "/test", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "201")
}

func TestLogging_LogsDuration(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	// Duration should be logged (in microseconds or milliseconds)
	assert.Contains(t, logOutput, "duration")
}

func TestLogging_Logs4xxAsWarn(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/notfound", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "warn")
}

func TestLogging_Logs5xxAsError(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/error", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "error")
}

func TestLogging_Logs2xxAsInfo(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/success", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "info")
}

func TestLogging_CapturesWrittenStatus(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Don't explicitly write status - should default to 200
		w.Write([]byte("hello"))
	})

	loggingHandler := Logging(logger)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	loggingHandler.ServeHTTP(w, req)

	logOutput := buf.String()
	assert.Contains(t, logOutput, "200")
}
