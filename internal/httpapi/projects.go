package httpapi

import (
	"net/http"
	"strconv"

	"github.com/mint-tea-lover/indie-craft/internal/project"
)

var projects = []project.Project{{ID: 1, Name: "First project"}}

func ListProjects(w http.ResponseWriter, r *http.Request) {
	RespondWithJSON(w, http.StatusOK, projects)
}

func GetProject(w http.ResponseWriter, r *http.Request) {
	projectId, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || projectId <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	for _, project := range projects {
		if project.ID == projectId {
			RespondWithJSON(w, http.StatusOK, project)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
}
