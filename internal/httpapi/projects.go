package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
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
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		respondWithJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		return
	}

	user, err := api.auth.CurrentUser(r.Context(), cookie.Value)
	if errors.Is(err, auth.ErrInvalidSession) {
		respondWithJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		return
	}
	if err != nil {
		log.Printf("get current user: %v", err)
		respondWithJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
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
		respondWithJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		log.Printf("create project: %v", err)
		respondWithJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}
