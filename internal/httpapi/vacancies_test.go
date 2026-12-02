package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type vacancyUpdateStub struct {
	vacancy.Repository
	update func(vacancyID, ownerID int64, input vacancy.UpdateInput) (vacancy.Vacancy, error)
}

func (s vacancyUpdateStub) Update(_ context.Context, vacancyID, ownerID int64, input vacancy.UpdateInput) (vacancy.Vacancy, error) {
	return s.update(vacancyID, ownerID, input)
}

func TestUpdateVacancy(t *testing.T) {
	for _, tc := range []struct {
		name        string
		body        string
		withSession bool
		repoErr     error
		wantStatus  int
	}{
		{"close and clear optional fields", `{"is_open":false,"hourly_rate_rub":null,"skill_ids":[]}`, true, nil, http.StatusOK},
		{"missing session", `{"is_open":false}`, false, nil, http.StatusUnauthorized},
		{"vacancy unavailable to owner", `{"is_open":false}`, true, vacancy.ErrNotFound, http.StatusNotFound},
		{"unknown skill", `{"skill_ids":[99]}`, true, vacancy.ErrSkillNotFound, http.StatusBadRequest},
		{"invalid hours", `{"hours_per_week":0}`, true, nil, http.StatusBadRequest},
		{"empty patch", `{}`, true, nil, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := vacancyUpdateStub{update: func(vacancyID, ownerID int64, input vacancy.UpdateInput) (vacancy.Vacancy, error) {
				if vacancyID != 7 || ownerID != 42 || !tc.withSession ||
					(tc.wantStatus != http.StatusOK && tc.repoErr == nil) {
					t.Fatalf("unexpected update for vacancy %d and owner %d", vacancyID, ownerID)
				}
				if tc.repoErr != nil {
					return vacancy.Vacancy{}, tc.repoErr
				}
				if input.IsOpen == nil || *input.IsOpen || !input.SetHourlyRate || input.HourlyRateRUB != nil ||
					input.SkillIDs == nil || len(input.SkillIDs) != 0 || input.Description != nil {
					t.Fatalf("unexpected update fields: %+v", input)
				}
				return vacancy.Vacancy{ID: vacancyID, Description: "Original description", Skills: []vacancy.Skill{}}, nil
			}}
			handler := httpapi.New(nil, vacancy.NewService(repo), nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodPatch, "/vacancies/7", strings.NewReader(tc.body))
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusOK {
				var got vacancy.Vacancy
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.ID != 7 || got.IsOpen || got.Description != "Original description" ||
					got.Skills == nil || len(got.Skills) != 0 || got.HourlyRateRUB != nil {
					t.Fatalf("unexpected response: %+v", got)
				}
			}
		})
	}
}

type vacancyRepoFunc func(context.Context, int64, int64, vacancy.CreateInput) (vacancy.Vacancy, error)

func (f vacancyRepoFunc) Create(ctx context.Context, projectID, ownerID int64, input vacancy.CreateInput) (vacancy.Vacancy, error) {
	return f(ctx, projectID, ownerID, input)
}

func (vacancyRepoFunc) Update(context.Context, int64, int64, vacancy.UpdateInput) (vacancy.Vacancy, error) {
	panic("unexpected vacancy update")
}

func (vacancyRepoFunc) ListOpen(context.Context, vacancy.OpenFilters) ([]vacancy.ListedVacancy, error) {
	panic("unexpected open vacancy list")
}

func (vacancyRepoFunc) ListOpenByProject(context.Context, int64) ([]vacancy.ListedVacancy, error) {
	panic("unexpected vacancy list")
}

func (vacancyRepoFunc) ListByOwnedProject(context.Context, int64, int64) ([]vacancy.ListedVacancy, error) {
	panic("unexpected owned vacancy list")
}

type openVacancyListStub struct {
	vacancy.Repository
	items   []vacancy.ListedVacancy
	filters *vacancy.OpenFilters
}

func (s openVacancyListStub) ListOpen(_ context.Context, filters vacancy.OpenFilters) ([]vacancy.ListedVacancy, error) {
	if s.filters != nil {
		*s.filters = filters
	}
	return s.items, nil
}

func TestListOpenVacanciesFilters(t *testing.T) {
	var filters vacancy.OpenFilters
	repo := openVacancyListStub{items: []vacancy.ListedVacancy{}, filters: &filters}
	handler := httpapi.New(nil, vacancy.NewService(repo), nil, nil, nil, false).Routes()
	request := httptest.NewRequest(http.MethodGet, "/vacancies?position_id=2&min_hours_per_week=5&max_hours_per_week=10", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body)
	}
	if filters.PositionID == nil || *filters.PositionID != 2 ||
		filters.MinHoursPerWeek == nil || *filters.MinHoursPerWeek != 5 ||
		filters.MaxHoursPerWeek == nil || *filters.MaxHoursPerWeek != 10 {
		t.Fatalf("unexpected filters: %+v", filters)
	}
}

func TestListOpenVacanciesRejectsInvalidFilters(t *testing.T) {
	handler := httpapi.New(nil, vacancy.NewService(nil), nil, nil, nil, false).Routes()
	for _, query := range []string{
		"position_id=0",
		"position_id=artist",
		"position_id=1&position_id=2",
		"min_hours_per_week=",
		"max_hours_per_week=169",
		"min_hours_per_week=10&max_hours_per_week=5",
		"skill_ids=1,0",
		"skill_ids=1,",
		"match_my_skills=yes",
		"match_my_skills=true&match_my_skills=false",
	} {
		t.Run(query, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/vacancies?"+query, nil))
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", response.Code, response.Body)
			}
		})
	}
}

func TestListOpenVacanciesSkillFilters(t *testing.T) {
	for _, tc := range []struct {
		query    string
		login    bool
		wantUser bool
		wantCode int
	}{
		{"skill_ids=2,5", false, false, http.StatusOK},
		{"skill_ids=2&skill_ids=5&match_my_skills=true", true, true, http.StatusOK},
		{"match_my_skills=true", false, false, http.StatusUnauthorized},
	} {
		t.Run(tc.query, func(t *testing.T) {
			var filters vacancy.OpenFilters
			items := []vacancy.ListedVacancy{{MatchedSkills: []vacancy.Skill{{ID: 2, Name: "Blender"}}}}
			repo := openVacancyListStub{items: items, filters: &filters}
			handler := httpapi.New(nil, vacancy.NewService(repo), nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodGet, "/vacancies?"+tc.query, nil)
			if tc.login {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantCode, response.Body)
			}
			if tc.wantCode != http.StatusOK {
				return
			}
			if !slices.Equal(filters.SkillIDs, []int64{2, 5}) ||
				(tc.wantUser && (filters.MatchUserID == nil || *filters.MatchUserID != 42)) ||
				(!tc.wantUser && filters.MatchUserID != nil) {
				t.Fatalf("unexpected skill filters: %+v", filters)
			}
			if !strings.Contains(response.Body.String(), `"matched_skills":[{"id":2,"name":"Blender"}]`) {
				t.Fatalf("missing matched skills: %s", response.Body)
			}
			if tc.wantUser && response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("expected personalized response to be non-cacheable")
			}
		})
	}
}

func TestListOpenVacancies(t *testing.T) {
	for _, tc := range []struct {
		name  string
		items []vacancy.ListedVacancy
	}{
		{"empty catalog", []vacancy.ListedVacancy{}},
		{"vacancies from different projects", []vacancy.ListedVacancy{
			{Vacancy: vacancy.Vacancy{ID: 8, ProjectID: 3, IsOpen: true}, PositionName: "Artist"},
			{Vacancy: vacancy.Vacancy{ID: 7, ProjectID: 2, IsOpen: true}, PositionName: "Designer"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := openVacancyListStub{items: tc.items}
			handler := httpapi.New(nil, vacancy.NewService(repo), nil, nil, nil, false).Routes()
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/vacancies", nil))

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
			}
			want, err := json.Marshal(tc.items)
			if err != nil {
				t.Fatal(err)
			}
			if response.Body.String() != string(want) {
				t.Fatalf("body = %s, want %s", response.Body, want)
			}
		})
	}
}

type vacancyListStub struct {
	vacancy.Repository
	list func(int64) ([]vacancy.ListedVacancy, error)
}

func (s vacancyListStub) ListOpenByProject(_ context.Context, projectID int64) ([]vacancy.ListedVacancy, error) {
	return s.list(projectID)
}

type ownedVacancyListStub struct {
	vacancy.Repository
	list func(projectID, ownerID int64) ([]vacancy.ListedVacancy, error)
}

func (s ownedVacancyListStub) ListByOwnedProject(_ context.Context, projectID, ownerID int64) ([]vacancy.ListedVacancy, error) {
	return s.list(projectID, ownerID)
}

func TestListMyProjectVacancies(t *testing.T) {
	for _, tc := range []struct {
		name        string
		withSession bool
		projectID   string
		items       []vacancy.ListedVacancy
		repoErr     error
		wantCode    int
	}{
		{"closed vacancy", true, "7", []vacancy.ListedVacancy{{Vacancy: vacancy.Vacancy{ID: 8}, PositionName: "Художник"}}, nil, http.StatusOK},
		{"no vacancies", true, "7", []vacancy.ListedVacancy{}, nil, http.StatusOK},
		{"project not owned or missing", true, "7", nil, vacancy.ErrProjectNotFound, http.StatusNotFound},
		{"no session", false, "7", nil, nil, http.StatusUnauthorized},
		{"invalid id", true, "0", nil, nil, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := ownedVacancyListStub{list: func(projectID, ownerID int64) ([]vacancy.ListedVacancy, error) {
				if !tc.withSession || tc.projectID != "7" || projectID != 7 || ownerID != 42 {
					t.Fatalf("unexpected lookup for project %d and owner %d", projectID, ownerID)
				}
				return tc.items, tc.repoErr
			}}
			handler := httpapi.New(nil, vacancy.NewService(repo), nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodGet, "/me/projects/"+tc.projectID+"/vacancies", nil)
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantCode, response.Body)
			}
			if tc.wantCode == http.StatusOK {
				want, err := json.Marshal(tc.items)
				if err != nil {
					t.Fatal(err)
				}
				if response.Body.String() != string(want) {
					t.Fatalf("body = %s, want %s", response.Body, want)
				}
			}
		})
	}
}

func TestListProjectVacancies(t *testing.T) {
	for _, tc := range []struct {
		name     string
		id       string
		items    []vacancy.ListedVacancy
		err      error
		wantCode int
	}{
		{"open vacancy", "7", []vacancy.ListedVacancy{{Vacancy: vacancy.Vacancy{ID: 8, IsOpen: true}, PositionName: "Художник"}}, nil, http.StatusOK},
		{"empty project", "7", []vacancy.ListedVacancy{}, nil, http.StatusOK},
		{"missing project", "7", nil, vacancy.ErrProjectNotFound, http.StatusNotFound},
		{"invalid id", "0", nil, nil, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := vacancyListStub{list: func(id int64) ([]vacancy.ListedVacancy, error) {
				if id != 7 {
					t.Fatalf("unexpected project ID: %d", id)
				}
				return tc.items, tc.err
			}}
			handler := httpapi.New(nil, vacancy.NewService(repo), nil, nil, nil, false).Routes()
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/projects/"+tc.id+"/vacancies", nil))
			if response.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantCode, response.Body)
			}
			if tc.wantCode == http.StatusOK {
				want, err := json.Marshal(tc.items)
				if err != nil {
					t.Fatal(err)
				}
				if response.Body.String() != string(want) {
					t.Fatalf("body = %s, want %s", response.Body, want)
				}
				if len(tc.items) > 0 && !strings.Contains(response.Body.String(), `"position_name":"Художник"`) {
					t.Fatal("missing position name")
				}
			}
		})
	}
}

func TestCreateVacancy(t *testing.T) {
	const body = `{"position_id":3,"description":"  Draw sprites  ","hours_per_week":10,"hourly_rate_rub":1500.50}`
	const withSkills = `{"position_id":3,"description":"  Draw sprites  ","hours_per_week":10,"hourly_rate_rub":1500.50,"skill_ids":[2,5]}`
	for _, tc := range []struct {
		name        string
		body        string
		withSession bool
		repoErr     error
		wantCode    int
	}{
		{"success", body, true, nil, http.StatusCreated},
		{"with skills", withSkills, true, nil, http.StatusCreated},
		{"unknown skill", withSkills, true, vacancy.ErrSkillNotFound, http.StatusBadRequest},
		{"duplicate skill", strings.Replace(withSkills, "[2,5]", "[2,2]", 1), true, nil, http.StatusBadRequest},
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
				skills := []vacancy.Skill{}
				if tc.body == withSkills {
					if !slices.Equal(input.SkillIDs, []int64{2, 5}) {
						t.Fatalf("unexpected skill IDs: %v", input.SkillIDs)
					}
					skills = []vacancy.Skill{{ID: 2, Name: "Blender"}, {ID: 5, Name: "Пиксель-арт"}}
				}
				return vacancy.Vacancy{ID: 8, ProjectID: projectID, HourlyRateRUB: input.HourlyRateRUB, Skills: skills}, tc.repoErr
			})
			handler := httpapi.New(nil, vacancy.NewService(repo), nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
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
				if tc.body == withSkills {
					if len(created.Skills) != 2 || created.Skills[0].Name != "Blender" {
						t.Fatalf("unexpected response skills: %v", created.Skills)
					}
				} else if created.Skills == nil || len(created.Skills) != 0 {
					t.Fatalf("expected an empty skills array, got %v", created.Skills)
				}
			}
		})
	}
}
