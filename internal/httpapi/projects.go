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
	RespondWithJSON(w, http.StatusOK, projects)
}

func (api *API) GetProject(w http.ResponseWriter, r *http.Request) {
	projectId, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || projectId <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	item, err := api.projects.GetByID(r.Context(), projectId)

	if errors.Is(err, project.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get project by id=%v: %v", projectId, err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	RespondWithJSON(w, http.StatusOK, item)
}
