package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/storo/tracely/internal/api/rest"
	"github.com/storo/tracely/internal/domain"
	"github.com/storo/tracely/internal/service"
)

// ProjectHandler handles project-related HTTP requests.
type ProjectHandler struct {
	projectService service.ProjectService
}

// NewProjectHandler creates a new ProjectHandler.
func NewProjectHandler(projectService service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
	}
}

// CreateProjectRequest represents the request body for creating a project.
type CreateProjectRequest struct {
	Name        string         `json:"name"`
	Description *string        `json:"description,omitempty"`
	Settings    map[string]any `json:"settings,omitempty"`
}

// CreateAPIKeyRequest represents the request body for creating an API key.
type CreateAPIKeyRequest struct {
	Name    string            `json:"name"`
	KeyType domain.APIKeyType `json:"key_type"`
}

// List handles GET /api/v1/projects.
func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	input := service.ProjectListInput{
		Limit:  20, // default
		Offset: 0,
	}

	// Parse pagination
	if limitStr := query.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			input.Limit = limit
		}
	}
	if offsetStr := query.Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			input.Offset = offset
		}
	}

	// Parse filters
	if name := query.Get("name"); name != "" {
		input.Name = &name
	}

	result, err := h.projectService.List(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	// Transform to response format
	items := make([]map[string]any, len(result.Items))
	for i, project := range result.Items {
		items[i] = projectToResponse(project)
	}

	rest.SuccessWithMeta(w, items, result.TotalCount, result.Limit, result.Offset)
}

// Create handles POST /api/v1/projects.
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProjectRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateProjectInput{
		Name:        req.Name,
		Description: req.Description,
		Settings:    req.Settings,
	}

	project, err := h.projectService.Create(r.Context(), input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Created(w, projectToResponse(project))
}

// GetByID handles GET /api/v1/projects/:id.
func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	project, err := h.projectService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, projectToResponse(project))
}

// Update handles PATCH /api/v1/projects/:id.
func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req CreateProjectRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.UpdateProjectInput{
		Name:        &req.Name,
		Description: req.Description,
		Settings:    req.Settings,
	}

	project, err := h.projectService.Update(r.Context(), id, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, projectToResponse(project))
}

// Delete handles DELETE /api/v1/projects/:id.
func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.projectService.Delete(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.NoContent(w)
}

// CreateAPIKey handles POST /api/v1/projects/:id/api-keys.
func (h *ProjectHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	var req CreateAPIKeyRequest
	if err := rest.DecodeJSON(r, &req); err != nil {
		rest.BadRequest(w, "Invalid JSON body")
		return
	}

	input := service.CreateAPIKeyInput{
		Name:    req.Name,
		KeyType: req.KeyType,
	}

	apiKey, err := h.projectService.CreateAPIKey(r.Context(), projectID, input)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	response := apiKeyToResponse(apiKey)
	// For secret keys, include the secret key value (only returned once on creation)
	if apiKey.KeyType == domain.APIKeyTypeSecret {
		response["secret_key"] = apiKey.PublicKey
	}

	rest.Created(w, response)
}

// RevokeAPIKey handles DELETE /api/v1/projects/:id/api-keys/:keyId.
func (h *ProjectHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	keyID := chi.URLParam(r, "keyId")

	err := h.projectService.RevokeAPIKey(r.Context(), projectID, keyID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.NoContent(w)
}

func projectToResponse(project *domain.Project) map[string]any {
	response := map[string]any{
		"id":         project.ID,
		"name":       project.Name,
		"created_at": project.CreatedAt,
		"updated_at": project.UpdatedAt,
	}

	if project.Description != nil {
		response["description"] = *project.Description
	}
	if project.Settings != nil {
		response["settings"] = project.Settings
	}

	return response
}

func apiKeyToResponse(key *domain.APIKey) map[string]any {
	return map[string]any{
		"id":         key.ID,
		"name":       key.Name,
		"public_key": key.PublicKey,
		"key_type":   key.KeyType,
		"created_at": key.CreatedAt,
	}
}

// GetStats handles GET /api/v1/projects/:id/stats.
func (h *ProjectHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")

	stats, err := h.projectService.GetStats(r.Context(), projectID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	rest.Success(w, statsToResponse(stats))
}

func statsToResponse(stats *service.ProjectStats) map[string]any {
	return map[string]any{
		"trace_count":       stats.TraceCount,
		"observation_count": stats.ObservationCount,
		"error_count":       stats.ErrorCount,
		"error_rate":        stats.ErrorRate,
		"avg_duration_ms":   stats.AvgDurationMs,
		"tokens_used":       stats.TokensUsed,
	}
}
