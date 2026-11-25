package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type vacancyRepoFunc func(context.Context, int64, int64, vacancy.CreateInput) (vacancy.Vacancy, error)

func (f vacancyRepoFunc) Create(ctx context.Context, projectID, ownerID int64, input vacancy.CreateInput) (vacancy.Vacancy, error) {
	return f(ctx, projectID, ownerID, input)
}

func TestCreateVacancy(t *testing.T) {
	const body = `{"position_id":3,"description":"  Draw sprites  ","hours_per_week":10,"hourly_rate_rub":1500.50}`
	for _, tc := range []struct {
		name        string
		body        string
		withSession bool
		repoErr     error
		wantCode    int
	}{
		{"success", body, true, nil, http.StatusCreated},
		{"no session", body, false, nil, http.StatusUnauthorized},
		{"project not owned", body, true, vacancy.ErrProjectNotFound, http.StatusNotFound},
		{"unknown position", body, true, vacancy.ErrPositionNotFound, http.StatusBadRequest},
		{"invalid hours", strings.Replace(body, ":10,", ":0,", 1), true, nil, http.StatusBadRequest},
		{"too many decimal places", strings.Replace(body, "1500.50", "1500.505", 1), true, nil, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := vacancyRepoFunc(func(_ context.Context, projectID, ownerID int64, input vacancy.CreateInput) (vacancy.Vacancy, error) {
				if tc.repoErr == nil && tc.wantCode != http.StatusCreated {
					t.Fatal("invalid request reached the repository")
				}
				if projectID != 7 || ownerID != 42 || input.PositionID != 3 || input.Description != "Draw sprites" ||
					input.HoursPerWeek != 10 || input.HourlyRateRUB == nil || *input.HourlyRateRUB != "1500.50" {
					t.Fatal("unexpected vacancy input")
				}
				return vacancy.Vacancy{ID: 8, ProjectID: projectID, HourlyRateRUB: input.HourlyRateRUB}, tc.repoErr
			})
			handler := httpapi.New(nil, vacancy.NewService(repo), auth.NewService(nil, activeSessionStub{}), false).Routes()
			request := httptest.NewRequest(http.MethodPost, "/projects/7/vacancies", strings.NewReader(tc.body))
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantCode, response.Body)
			}
			if tc.wantCode == http.StatusCreated {
				var created vacancy.Vacancy
				if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
					t.Fatal(err)
				}
				if created.ID != 8 || created.ProjectID != 7 || created.HourlyRateRUB == nil || *created.HourlyRateRUB != "1500.50" {
					t.Fatalf("unexpected vacancy: %+v", created)
				}
			}
		})
	}
}
