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

func (createProjectStub) Create(_ context.Context, ownerID int64, input project.CreateInput) (project.Project, error) {
	return project.Project{
		ID: 7, OwnerID: ownerID, GenreID: input.GenreID,
		Name: input.Name, Description: input.Description, Status: project.StatusActive,
	}, nil
}

func TestCreateProjectReturnsCreatedProject(t *testing.T) {
	api := httpapi.New(project.NewService(createProjectStub{}), auth.NewService(nil, activeSessionStub{}), false)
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
