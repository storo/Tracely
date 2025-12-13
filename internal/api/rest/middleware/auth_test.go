package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
	"github.com/storo/tracely/test/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestAuth_ValidAPIKey(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectService := mocks.NewMockProjectService(ctrl)
	project := &domain.Project{ID: "proj-123", Name: "Test Project"}

	mockProjectService.EXPECT().
		GetByAPIKey(gomock.Any(), "valid-api-key").
		Return(project, nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check that project is in context
		proj := GetProjectFromContext(r.Context())
		assert.NotNil(t, proj)
		assert.Equal(t, "proj-123", proj.ID)
		w.WriteHeader(http.StatusOK)
	})

	authHandler := Auth(mockProjectService)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "valid-api-key")
	w := httptest.NewRecorder()

	authHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuth_MissingAPIKey(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectService := mocks.NewMockProjectService(ctrl)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called")
	})

	authHandler := Auth(mockProjectService)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	// No X-API-Key header
	w := httptest.NewRecorder()

	authHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "UNAUTHORIZED")
}

func TestAuth_InvalidAPIKey(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectService := mocks.NewMockProjectService(ctrl)

	mockProjectService.EXPECT().
		GetByAPIKey(gomock.Any(), "invalid-key").
		Return(nil, service.ErrAPIKeyNotFound)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called")
	})

	authHandler := Auth(mockProjectService)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "invalid-key")
	w := httptest.NewRecorder()

	authHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "UNAUTHORIZED")
}

func TestAuth_EmptyAPIKey(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectService := mocks.NewMockProjectService(ctrl)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called")
	})

	authHandler := Auth(mockProjectService)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "")
	w := httptest.NewRecorder()

	authHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_AuthorizationBearerHeader(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockProjectService := mocks.NewMockProjectService(ctrl)
	project := &domain.Project{ID: "proj-456", Name: "Test Project"}

	mockProjectService.EXPECT().
		GetByAPIKey(gomock.Any(), "bearer-token").
		Return(project, nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proj := GetProjectFromContext(r.Context())
		assert.NotNil(t, proj)
		assert.Equal(t, "proj-456", proj.ID)
		w.WriteHeader(http.StatusOK)
	})

	authHandler := Auth(mockProjectService)(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer bearer-token")
	w := httptest.NewRecorder()

	authHandler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetProjectFromContext_NoProject(t *testing.T) {
	ctx := context.Background()
	proj := GetProjectFromContext(ctx)
	assert.Nil(t, proj)
}

func TestGetProjectFromContext_WithProject(t *testing.T) {
	project := &domain.Project{ID: "proj-123", Name: "Test"}
	ctx := context.WithValue(context.Background(), projectContextKey, project)

	proj := GetProjectFromContext(ctx)

	assert.NotNil(t, proj)
	assert.Equal(t, "proj-123", proj.ID)
}
