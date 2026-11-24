package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/mint-tea-lover/indie-craft/internal/project"
)

func (api *API) ListProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := api.projects.List(r.Context())

	if err != nil {
		log.Printf("list projects: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	respondWithJSON(w, http.StatusOK, projects)
}

func (api *API) GetProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || projectID <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	item, err := api.projects.GetByID(r.Context(), projectID)

	if errors.Is(err, project.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get project by id=%v: %v", projectID, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	respondWithJSON(w, http.StatusOK, item)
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

	created, err := api.projects.Create(r.Context(), user.ID, project.CreateInput(request))
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusCreated, created)
	case errors.Is(err, project.ErrInvalidProjectData), errors.Is(err, project.ErrGenreNotFound):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, "create project", err)
	}
}
