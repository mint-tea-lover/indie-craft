package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type createVacancyRequest struct {
	PositionID    int64        `json:"position_id"`
	Description   string       `json:"description"`
	HoursPerWeek  int16        `json:"hours_per_week"`
	HourlyRateRUB *json.Number `json:"hourly_rate_rub"`
	SkillIDs      []int64      `json:"skill_ids"`
}

type updateVacancyRequest struct {
	PositionID    *int64          `json:"position_id"`
	Description   *string         `json:"description"`
	HoursPerWeek  *int16          `json:"hours_per_week"`
	HourlyRateRUB json.RawMessage `json:"hourly_rate_rub"`
	SkillIDs      []int64         `json:"skill_ids"`
	IsOpen        *bool           `json:"is_open"`
}

func (api *API) UpdateVacancy(w http.ResponseWriter, r *http.Request) {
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

	var request updateVacancyRequest
	if err := decodeJSON(w, r, &request); err != nil {
		respondWithBodyError(w, err)
		return
	}
	input := vacancy.UpdateInput{
		PositionID: request.PositionID, Description: request.Description, HoursPerWeek: request.HoursPerWeek,
		SetHourlyRate: request.HourlyRateRUB != nil, SkillIDs: request.SkillIDs, IsOpen: request.IsOpen,
	}
	if input.SetHourlyRate {
		var number *json.Number
		if err := json.Unmarshal(request.HourlyRateRUB, &number); err != nil {
			respondWithError(w, http.StatusBadRequest, "hourly_rate_rub must be a number or null")
			return
		}
		if number != nil {
			rate := number.String()
			input.HourlyRateRUB = &rate
		}
	}

	updated, err := api.vacancies.Update(r.Context(), vacancyID, user.ID, input)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, updated)
	case errors.Is(err, vacancy.ErrNotFound):
		respondWithError(w, http.StatusNotFound, "vacancy not found")
	case errors.Is(err, vacancy.ErrInvalidData), errors.Is(err, vacancy.ErrPositionNotFound), errors.Is(err, vacancy.ErrSkillNotFound):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, "update vacancy", err)
	}
}

func (api *API) ListOpenVacancies(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid query parameters")
		return
	}

	var filters vacancy.OpenFilters
	for _, field := range []struct {
		name string
		dest **int64
	}{
		{"position_id", &filters.PositionID},
		{"min_hours_per_week", &filters.MinHoursPerWeek},
		{"max_hours_per_week", &filters.MaxHoursPerWeek},
	} {
		values := query[field.name]
		if len(values) == 0 {
			continue
		}
		if len(values) != 1 {
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("%s must be provided once", field.name))
			return
		}
		value, err := strconv.ParseInt(values[0], 10, 64)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, fmt.Sprintf("%s must be an integer", field.name))
			return
		}
		*field.dest = &value
	}

	for _, value := range query["skill_ids"] {
		for _, rawID := range strings.Split(value, ",") {
			id, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil || id <= 0 {
				respondWithError(w, http.StatusBadRequest, "skill_ids must contain positive integers")
				return
			}
			filters.SkillIDs = append(filters.SkillIDs, id)
		}
	}

	if values := query["match_my_skills"]; len(values) > 0 {
		if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
			respondWithError(w, http.StatusBadRequest, "match_my_skills must be true or false and provided once")
			return
		}
		if values[0] == "true" {
			api.requireAuth(func(w http.ResponseWriter, r *http.Request) {
				user, _ := currentUserFromContext(r.Context())
				filters.MatchUserID = &user.ID
				api.respondWithOpenVacancies(w, r, filters)
			})(w, r)
			return
		}
	}
	api.respondWithOpenVacancies(w, r, filters)
}

func (api *API) respondWithOpenVacancies(w http.ResponseWriter, r *http.Request, filters vacancy.OpenFilters) {
	items, err := api.vacancies.ListOpen(r.Context(), filters)
	switch {
	case err == nil:
		respondWithJSON(w, http.StatusOK, items)
	case errors.Is(err, vacancy.ErrInvalidData):
		respondWithError(w, http.StatusBadRequest, err.Error())
	default:
		respondWithInternalError(w, "list open vacancies", err)
	}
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
