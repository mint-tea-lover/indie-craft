package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type createVacancyRequest struct {
	PositionID    int64        `json:"position_id"`
	Description   string       `json:"description"`
	HoursPerWeek  int16        `json:"hours_per_week"`
	HourlyRateRUB *json.Number `json:"hourly_rate_rub"`
	SkillIDs      []int64      `json:"skill_ids"`
}

func (api *API) ListOpenVacancies(w http.ResponseWriter, r *http.Request) {
	items, err := api.vacancies.ListOpen(r.Context())
	if err != nil {
		respondWithInternalError(w, "list open vacancies", err)
		return
	}

	respondWithJSON(w, http.StatusOK, items)
}

func (api *API) ListProjectVacancies(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseProjectID(r)
	if err != nil || projectID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid project id")
		return
	}

	items, err := api.vacancies.ListOpenByProject(r.Context(), projectID)
	respondWithVacancyList(w, items, err)
}

func (api *API) ListMyProjectVacancies(w http.ResponseWriter, r *http.Request) {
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

	items, err := api.vacancies.ListByOwnedProject(r.Context(), projectID, user.ID)
	respondWithVacancyList(w, items, err)
}

func respondWithVacancyList(w http.ResponseWriter, items []vacancy.ListedVacancy, err error) {
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, items)
	case errors.Is(err, vacancy.ErrProjectNotFound):
		respondWithError(w, http.StatusNotFound, "project not found")
	default:
		respondWithInternalError(w, "list project vacancies", err)
	}
}

func (api *API) CreateVacancy(w http.ResponseWriter, r *http.Request) {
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

	var request createVacancyRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}

	input := vacancy.CreateInput{
		PositionID: request.PositionID, Description: request.Description, HoursPerWeek: request.HoursPerWeek, SkillIDs: request.SkillIDs,
	}
	if request.HourlyRateRUB != nil {
		rate := request.HourlyRateRUB.String()
		input.HourlyRateRUB = &rate
	}

	created, err := api.vacancies.Create(r.Context(), projectID, user.ID, input)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusCreated, created)
	case errors.Is(err, vacancy.ErrProjectNotFound):
		respondWithError(w, http.StatusNotFound, "project not found")
	case errors.Is(err, vacancy.ErrInvalidData), errors.Is(err, vacancy.ErrPositionNotFound), errors.Is(err, vacancy.ErrSkillNotFound):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, "create vacancy", err)
	}
}
