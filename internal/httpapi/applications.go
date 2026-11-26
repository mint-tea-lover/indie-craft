package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/mint-tea-lover/indie-craft/internal/application"
)

func (api *API) CreateApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	vacancyID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || vacancyID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid vacancy id")
		return
	}

	var request struct {
		Message string `json:"message"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}

	created, err := api.applications.Create(r.Context(), vacancyID, user.ID, request.Message)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusCreated, created)
	case errors.Is(err, application.ErrVacancyUnavailable):
		respondWithError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, application.ErrAlreadyApplied):
		respondWithError(w, http.StatusConflict, err.Error())
	case errors.Is(err, application.ErrInvalidMessage):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, "create application", err)
	}
}
