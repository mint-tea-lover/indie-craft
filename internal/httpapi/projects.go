package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/mint-tea-lover/indie-craft/internal/project"
)

func (api *API) ListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := api.projects.List(r.Context())

	if err != nil {
		respondWithInternalError(w, "list projects", err)
		return
	}
	respondWithJSON(w, http.StatusOK, projects)
}

func (api *API) ListMyProjects(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	projects, err := api.projects.ListByOwner(r.Context(), user.ID)
	if err != nil {
		respondWithInternalError(w, "list current user's projects", err)
		return
	}
	respondWithJSON(w, http.StatusOK, projects)
}

func (api *API) GetProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseProjectID(r)

	if err != nil || projectID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	item, err := api.projects.GetByID(r.Context(), projectID)
	respondWithProject(w, item, err, projectID)
}

func (api *API) GetMyProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	projectID, err := parseProjectID(r)
	if err != nil || projectID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	item, err := api.projects.GetByOwner(r.Context(), projectID, user.ID)
	respondWithProject(w, item, err, projectID)
}

func respondWithProject(w http.ResponseWriter, item project.Project, err error, projectID int64) {
	if errors.Is(err, project.ErrNotFound) {
		respondWithError(w, http.StatusNotFound, "project not found")
		return
	}
	if err != nil {
		respondWithInternalError(w, fmt.Sprintf("get project by id=%d", projectID), err)
		return
	}
	respondWithJSON(w, http.StatusOK, item)
}

func (api *API) ListProjectMembers(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	projectID, err := parseProjectID(r)
	if err != nil || projectID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	members, err := api.projects.ListMembers(r.Context(), projectID, user.ID)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, members)
	case errors.Is(err, project.ErrNotFound):
		respondWithError(w, http.StatusNotFound, "project not found")
	default:
		respondWithInternalError(w, "list project members", err)
	}
}

type createProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	GenreID     int64  `json:"genre_id"`
}

func (api *API) CreateProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var request createProjectRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}

	created, err := api.projects.Create(r.Context(), user.ID, project.ProjectInput(request))
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusCreated, created)
	case errors.Is(err, project.ErrInvalidProjectData), errors.Is(err, project.ErrGenreNotFound):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, "create project", err)
	}
}

type updateProjectRequest struct {
	Name        *string         `json:"name"`
	Description *string         `json:"description"`
	GenreID     *int64          `json:"genre_id"`
	Status      *project.Status `json:"status"`
}

func (api *API) UpdateProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	projectID, err := parseProjectID(r)

	if err != nil || projectID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	var request updateProjectRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}

	updated, err := api.projects.Update(r.Context(), projectID, user.ID, project.UpdateInput(request))
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, updated)
	case errors.Is(err, project.ErrNotFound):
		respondWithError(w, http.StatusNotFound, "project not found")
	case errors.Is(err, project.ErrInvalidProjectData), errors.Is(err, project.ErrGenreNotFound):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, fmt.Sprintf("update project by id=%d", projectID), err)
	}
}

func parseProjectID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}
