package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mint-tea-lover/indie-craft/internal/application"
	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
)

type applicationRepoFunc func(vacancyID, userID int64, message *string) (application.Application, error)

func (f applicationRepoFunc) Create(_ context.Context, vacancyID, userID int64, message *string) (application.Application, error) {
	return f(vacancyID, userID, message)
}

func (applicationRepoFunc) ListByOwnedVacancy(context.Context, int64, int64) ([]application.ListedApplication, error) {
	panic("unexpected list of applications")
}

func (applicationRepoFunc) ListByApplicant(context.Context, int64) ([]application.Application, error) {
	panic("unexpected list of outgoing applications")
}

type applicantListStub struct {
	application.Repository
	list func(userID int64) ([]application.Application, error)
}

func (stub applicantListStub) ListByApplicant(_ context.Context, userID int64) ([]application.Application, error) {
	return stub.list(userID)
}

func TestListMyApplications(t *testing.T) {
	for _, tc := range []struct {
		name        string
		withSession bool
		items       []application.Application
		wantStatus  int
	}{
		{"sent applications", true, []application.Application{{ID: 8, UserID: 42, VacancyID: 7, Status: application.StatusAccepted}}, http.StatusOK},
		{"empty list", true, []application.Application{}, http.StatusOK},
		{"no session", false, nil, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := applicantListStub{list: func(userID int64) ([]application.Application, error) {
				if !tc.withSession || userID != 42 {
					t.Fatalf("unexpected lookup for applicant %d", userID)
				}
				return tc.items, nil
			}}
			handler := httpapi.New(nil, nil, application.NewService(repo), auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodGet, "/me/applications?user_id=99", nil)
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusOK {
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

func (applicationRepoFunc) Review(context.Context, int64, int64, string) (application.Application, error) {
	panic("unexpected review of application")
}

type applicationReviewStub struct {
	application.Repository
	review func(applicationID, ownerID int64, status string) (application.Application, error)
}

func (s applicationReviewStub) Review(_ context.Context, applicationID, ownerID int64, status string) (application.Application, error) {
	return s.review(applicationID, ownerID, status)
}

func TestReviewApplication(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    string
		noSession bool
		repoErr   error
		wantCode  int
	}{
		{"accept", application.StatusAccepted, false, nil, http.StatusOK},
		{"reject", application.StatusRejected, false, nil, http.StatusOK},
		{"invalid status", application.StatusPending, false, nil, http.StatusBadRequest},
		{"not owned", application.StatusAccepted, false, application.ErrNotFound, http.StatusNotFound},
		{"already reviewed", application.StatusRejected, false, application.ErrNotPending, http.StatusConflict},
		{"already a member", application.StatusAccepted, false, application.ErrAlreadyMember, http.StatusConflict},
		{"no session", application.StatusAccepted, true, nil, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := applicationReviewStub{review: func(applicationID, ownerID int64, status string) (application.Application, error) {
				if tc.noSession || tc.wantCode == http.StatusBadRequest {
					t.Fatal("invalid request reached the repository")
				}
				if applicationID != 8 || ownerID != 42 || status != tc.status {
					t.Fatalf("unexpected review for application %d, owner %d, status %q", applicationID, ownerID, status)
				}
				return application.Application{ID: applicationID, Status: status}, tc.repoErr
			}}
			handler := httpapi.New(nil, nil, application.NewService(repo), auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodPatch, "/applications/8", strings.NewReader(`{"status":"`+tc.status+`"}`))
			if !tc.noSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantCode, response.Body)
			}
			if tc.wantCode == http.StatusOK {
				var got application.Application
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.ID != 8 || got.Status != tc.status {
					t.Fatalf("unexpected reviewed application: %+v", got)
				}
			}
		})
	}
}

type applicationListStub struct {
	application.Repository
	list func(vacancyID, ownerID int64) ([]application.ListedApplication, error)
}

func (s applicationListStub) ListByOwnedVacancy(_ context.Context, vacancyID, ownerID int64) ([]application.ListedApplication, error) {
	return s.list(vacancyID, ownerID)
}

func TestListVacancyApplications(t *testing.T) {
	for _, tc := range []struct {
		name        string
		withSession bool
		items       []application.ListedApplication
		repoErr     error
		wantStatus  int
	}{
		{"with applications", true, []application.ListedApplication{{
			Application:   application.Application{ID: 8, UserID: 43, VacancyID: 7, Status: "pending"},
			ApplicantName: "Maria", ApplicantUsername: "maria_dev",
		}}, nil, http.StatusOK},
		{"empty", true, []application.ListedApplication{}, nil, http.StatusOK},
		{"vacancy not owned or missing", true, nil, application.ErrVacancyUnavailable, http.StatusNotFound},
		{"no session", false, nil, nil, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := applicationListStub{list: func(vacancyID, ownerID int64) ([]application.ListedApplication, error) {
				if !tc.withSession || vacancyID != 7 || ownerID != 42 {
					t.Fatalf("unexpected lookup for vacancy %d and owner %d", vacancyID, ownerID)
				}
				return tc.items, tc.repoErr
			}}
			handler := httpapi.New(nil, nil, application.NewService(repo), auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodGet, "/vacancies/7/applications", nil)
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusOK {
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

func TestCreateApplication(t *testing.T) {
	for _, tc := range []struct {
		name       string
		body       string
		noSession  bool
		repoErr    error
		wantStatus int
	}{
		{name: "with message", body: `{"message":"  I can help  "}`, wantStatus: http.StatusCreated},
		{name: "without message", body: `{}`, wantStatus: http.StatusCreated},
		{name: "duplicate", body: `{}`, repoErr: application.ErrAlreadyApplied, wantStatus: http.StatusConflict},
		{name: "unavailable", body: `{}`, repoErr: application.ErrVacancyUnavailable, wantStatus: http.StatusNotFound},
		{name: "no session", body: `{}`, noSession: true, wantStatus: http.StatusUnauthorized},
		{name: "invalid message", body: `{"message":"a\u0000b"}`, wantStatus: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := applicationRepoFunc(func(vacancyID, userID int64, message *string) (application.Application, error) {
				if tc.noSession || tc.wantStatus == http.StatusBadRequest {
					t.Fatal("invalid request reached the repository")
				}
				if vacancyID != 7 || userID != 42 {
					t.Fatalf("unexpected vacancy %d or user %d", vacancyID, userID)
				}
				if tc.body == `{}` && message != nil {
					t.Fatal("expected no message")
				}
				if tc.body != `{}` && (message == nil || *message != "I can help") {
					t.Fatal("expected a trimmed message")
				}
				return application.Application{ID: 8, VacancyID: vacancyID, UserID: userID, Status: "pending", Message: message}, tc.repoErr
			})
			handler := httpapi.New(nil, nil, application.NewService(repo), auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodPost, "/vacancies/7/applications", strings.NewReader(tc.body))
			if !tc.noSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusCreated {
				var got application.Application
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.ID != 8 || got.UserID != 42 || got.VacancyID != 7 || got.Status != "pending" {
					t.Fatalf("unexpected application: %+v", got)
				}
			}
		})
	}
}
