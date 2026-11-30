package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/mint-tea-lover/indie-craft/internal/application"
)

func (api *API) ListMyApplications(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	items, err := api.applications.ListByApplicant(r.Context(), user.ID)
	if err != nil {
		respondWithInternalError(w, "list current user's applications", err)
		return
	}
	respondWithJSON(w, http.StatusOK, items)
}

func (api *API) ReviewApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	applicationID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || applicationID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid application id")
		return
	}

	var request struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}

	reviewed, err := api.applications.Review(r.Context(), applicationID, user.ID, request.Status)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, reviewed)
	case errors.Is(err, application.ErrNotFound):
		respondWithError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, application.ErrInvalidDecision):
		respondWithError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, application.ErrNotPending), errors.Is(err, application.ErrAlreadyMember):
		respondWithError(w, http.StatusConflict, err.Error())
	default:
		respondWithInternalError(w, "review application", err)
	}
}

func (api *API) ListVacancyApplications(w http.ResponseWriter, r *http.Request) {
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

	items, err := api.applications.ListByOwnedVacancy(r.Context(), vacancyID, user.ID)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, items)
	case errors.Is(err, application.ErrVacancyUnavailable):
		respondWithError(w, http.StatusNotFound, "vacancy not found")
	default:
		respondWithInternalError(w, "list vacancy applications", err)
	}
}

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
