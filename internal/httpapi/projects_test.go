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
	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type activeSessionStub struct{ auth.SessionStorage }

func (activeSessionStub) FindActiveUserByTokenHash(context.Context, string) (auth.CurrentUser, error) {
	return auth.CurrentUser{ID: 42}, nil
}

type createProjectStub struct{ project.Repository }

type ownedProjectStub struct {
	project.Repository
	get func(projectID, ownerID int64) (project.Project, error)
}

func (stub ownedProjectStub) GetByOwner(_ context.Context, projectID, ownerID int64) (project.Project, error) {
	return stub.get(projectID, ownerID)
}

func TestGetMyArchivedProject(t *testing.T) {
	repo := ownedProjectStub{get: func(projectID, ownerID int64) (project.Project, error) {
		if ownerID != 42 {
			t.Fatalf("owner ID = %d, want 42", ownerID)
		}
		if projectID != 7 {
			return project.Project{}, project.ErrNotFound
		}
		return project.Project{ID: 7, OwnerID: ownerID, Status: project.StatusArchived}, nil
	}}
	handler := httpapi.New(project.NewService(repo), nil, nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
	for _, tc := range []struct {
		path       string
		withCookie bool
		wantStatus int
	}{
		{"/me/projects/7", true, http.StatusOK},
		{"/me/projects/8", true, http.StatusNotFound},
		{"/me/projects/7", false, http.StatusUnauthorized},
	} {
		request := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.withCookie {
			request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != tc.wantStatus {
			t.Fatalf("GET %s: status = %d, want %d", tc.path, response.Code, tc.wantStatus)
		}
		if tc.wantStatus == http.StatusOK {
			var got project.Project
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if got.ID != 7 || got.OwnerID != 42 || got.Status != project.StatusArchived {
				t.Fatalf("unexpected project: %+v", got)
			}
		}
	}
}

func TestUpdateMyProjectStatus(t *testing.T) {
	repo := updateProjectStub{update: func(projectID, ownerID int64, input project.UpdateInput) (project.Project, error) {
		if projectID != 7 || ownerID != 42 || input.Status == nil || *input.Status != project.StatusActive {
			t.Fatal("expected status active for project 7 and owner 42")
		}
		return project.Project{ID: projectID, OwnerID: ownerID, Status: *input.Status}, nil
	}}
	handler := httpapi.New(project.NewService(repo), nil, nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
	request := httptest.NewRequest(http.MethodPatch, "/me/projects/7", strings.NewReader(`{"status":"active"}`))
	request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body)
	}
}

type projectMembersStub struct {
	project.Repository
	list func(projectID, viewerID int64) ([]project.Member, error)
}

func (s projectMembersStub) ListMembers(_ context.Context, projectID, viewerID int64) ([]project.Member, error) {
	return s.list(projectID, viewerID)
}

func TestListProjectMembers(t *testing.T) {
	for _, tc := range []struct {
		name       string
		withCookie bool
		members    []project.Member
		err        error
		wantStatus int
	}{
		{"members", true, []project.Member{{UserID: 11, Username: "artist", PositionName: "Художник"}}, nil, http.StatusOK},
		{"empty", true, []project.Member{}, nil, http.StatusOK},
		{"not visible", true, nil, project.ErrNotFound, http.StatusNotFound},
		{"no session", false, nil, nil, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := projectMembersStub{list: func(projectID, viewerID int64) ([]project.Member, error) {
				if !tc.withCookie || projectID != 7 || viewerID != 42 {
					t.Fatalf("unexpected member lookup for project %d and viewer %d", projectID, viewerID)
				}
				return tc.members, tc.err
			}}
			handler := httpapi.New(project.NewService(repo), nil, nil, auth.NewService(nil, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodGet, "/projects/7/members", nil)
			if tc.withCookie {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusOK {
				want, err := json.Marshal(tc.members)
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

func (createProjectStub) Create(_ context.Context, ownerID int64, input project.ProjectInput) (project.Project, error) {
	return project.Project{
		ID: 7, OwnerID: ownerID, GenreID: input.GenreID,
		Name: input.Name, Description: input.Description, Status: project.StatusActive,
	}, nil
}

func TestCreateProjectReturnsCreatedProject(t *testing.T) {
	api := httpapi.New(project.NewService(createProjectStub{}), nil, nil, auth.NewService(nil, activeSessionStub{}), nil, false)
	request := httptest.NewRequest(http.MethodPost, "/projects",
		strings.NewReader(`{"name":"  New game  ","description":"A platformer","genre_id":3}`))
	request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
	response := httptest.NewRecorder()
	api.Routes().ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", response.Code, response.Body)
	}
	var got project.Project
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	want := project.Project{ID: 7, OwnerID: 42, GenreID: 3, Name: "New game", Description: "A platformer", Status: project.StatusActive}
	if got != want {
		t.Fatalf("project = %+v, want %+v", got, want)
	}
}

type updateProjectStub struct {
	project.Repository
	update func(projectID, ownerID int64, input project.UpdateInput) (project.Project, error)
}

func (stub updateProjectStub) Update(_ context.Context, projectID, ownerID int64, input project.UpdateInput) (project.Project, error) {
	return stub.update(projectID, ownerID, input)
}

func TestUpdateProject(t *testing.T) {
	for _, tc := range []struct {
		name        string
		body        string
		withSession bool
		wantUpdate  bool
		repoErr     error
		wantStatus  int
	}{
		{name: "owner updates name", body: `{"name":"  New name  "}`, withSession: true, wantUpdate: true, wantStatus: http.StatusOK},
		{name: "missing session", body: `{"name":"New name"}`, wantStatus: http.StatusUnauthorized},
		{name: "empty update", body: `{}`, withSession: true, wantStatus: http.StatusBadRequest},
		{name: "blank name", body: `{"name":"  "}`, withSession: true, wantStatus: http.StatusBadRequest},
		{name: "owner cannot be changed", body: `{"owner_id":123}`, withSession: true, wantStatus: http.StatusBadRequest},
		{name: "no owned project", body: `{"name":"New name"}`, withSession: true, wantUpdate: true, repoErr: project.ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "unknown genre", body: `{"genre_id":999}`, withSession: true, wantUpdate: true, repoErr: project.ErrGenreNotFound, wantStatus: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := updateProjectStub{update: func(projectID, ownerID int64, input project.UpdateInput) (project.Project, error) {
				if !tc.wantUpdate || projectID != 7 || ownerID != 42 {
					t.Fatalf("unexpected update for project %d and owner %d", projectID, ownerID)
				}
				if tc.repoErr != nil {
					return project.Project{}, tc.repoErr
				}
				if input.Name == nil || *input.Name != "New name" || input.Description != nil || input.GenreID != nil || input.Status != nil {
					t.Fatal("expected only the normalized name")
				}
				return project.Project{ID: projectID, OwnerID: ownerID, Name: *input.Name, Description: "Original description", GenreID: 3}, nil
			}}
			api := httpapi.New(project.NewService(repo), nil, nil, auth.NewService(nil, activeSessionStub{}), nil, false)
			request := httptest.NewRequest(http.MethodPatch, "/projects/7", strings.NewReader(tc.body))
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			api.Routes().ServeHTTP(response, request)

			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusOK {
				var got project.Project
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.ID != 7 || got.OwnerID != 42 || got.Name != "New name" || got.Description != "Original description" || got.GenreID != 3 {
					t.Fatalf("unexpected updated project: %+v", got)
				}
			}
		})
	}
}

func TestUpdateProjectStatus(t *testing.T) {
	for _, status := range []project.Status{project.StatusActive, project.StatusCompleted, project.StatusArchived, "draft", ""} {
		t.Run("status="+string(status), func(t *testing.T) {
			wantCode := http.StatusOK
			if status == "draft" || status == "" {
				wantCode = http.StatusBadRequest
			}
			repo := updateProjectStub{update: func(projectID, ownerID int64, input project.UpdateInput) (project.Project, error) {
				if wantCode != http.StatusOK || projectID != 7 || ownerID != 42 || input.Status == nil || *input.Status != status {
					t.Fatal("unexpected status update")
				}
				if input.Name != nil || input.Description != nil || input.GenreID != nil {
					t.Fatal("expected only the status to be updated")
				}
				return project.Project{ID: projectID, OwnerID: ownerID, Status: status}, nil
			}}
			api := httpapi.New(project.NewService(repo), nil, nil, auth.NewService(nil, activeSessionStub{}), nil, false)
			body := strings.NewReader(`{"status":"` + string(status) + `"}`)
			request := httptest.NewRequest(http.MethodPatch, "/projects/7", body)
			request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			response := httptest.NewRecorder()
			api.Routes().ServeHTTP(response, request)

			if response.Code != wantCode {
				t.Fatalf("status code = %d, want %d: %s", response.Code, wantCode, response.Body)
			}
			if wantCode == http.StatusOK {
				var got project.Project
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.Status != status {
					t.Fatalf("project status = %q, want %q", got.Status, status)
				}
			}
		})
	}
}
