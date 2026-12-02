package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
)

type profileRepoStub struct {
	auth.UserRepository
	update func(int64, auth.UpdateProfileInput) (auth.Profile, error)
}

func (repo profileRepoStub) UpdateProfile(_ context.Context, userID int64, input auth.UpdateProfileInput) (auth.Profile, error) {
	return repo.update(userID, input)
}

func TestUpdateMe(t *testing.T) {
	for _, tc := range []struct {
		name        string
		body        string
		wantSkills  []int64
		err         error
		withSession bool
		wantStatus  int
	}{
		{"update profile", `{"name":"  Daria  ","username":" DARIA_DEV ","bio":" Hello ","skill_ids":[2,5]}`, []int64{2, 5}, nil, true, http.StatusOK},
		{"leave skills unchanged", `{"bio":""}`, nil, nil, true, http.StatusOK},
		{"clear skills", `{"skill_ids":[]}`, []int64{}, nil, true, http.StatusOK},
		{"unknown skill", `{"skill_ids":[99]}`, []int64{99}, auth.ErrSkillNotFound, true, http.StatusBadRequest},
		{"duplicate skill", `{"skill_ids":[2,2]}`, nil, nil, true, http.StatusBadRequest},
		{"taken username", `{"username":"taken"}`, nil, auth.ErrUsernameTaken, true, http.StatusConflict},
		{"no session", `{"name":"Daria"}`, nil, nil, false, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := profileRepoStub{update: func(userID int64, input auth.UpdateProfileInput) (auth.Profile, error) {
				if !tc.withSession || (tc.wantStatus == http.StatusBadRequest && tc.err == nil) {
					t.Fatal("invalid request reached the repository")
				}
				if userID != 42 || (input.SkillIDs == nil) != (tc.wantSkills == nil) || !slices.Equal(input.SkillIDs, tc.wantSkills) {
					t.Fatalf("unexpected profile update for user %d with skills %v", userID, input.SkillIDs)
				}
				if tc.name == "update profile" &&
					(input.Name == nil || *input.Name != "Daria" || input.Username == nil || *input.Username != "daria_dev" || input.Bio == nil || *input.Bio != "Hello") {
					t.Fatal("expected normalized profile fields")
				}
				if tc.name == "leave skills unchanged" && (input.Bio == nil || *input.Bio != "") {
					t.Fatal("expected an empty bio to reach the repository")
				}
				return auth.Profile{CurrentUser: auth.CurrentUser{ID: userID}, Skills: []auth.Skill{}}, tc.err
			}}
			handler := httpapi.New(nil, nil, nil, auth.NewService(repo, activeSessionStub{}), nil, false).Routes()
			request := httptest.NewRequest(http.MethodPatch, "/me", strings.NewReader(tc.body))
			if tc.withSession {
				request.AddCookie(&http.Cookie{Name: "session_token", Value: "test-session-token"})
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body)
			}
			if tc.wantStatus == http.StatusOK {
				var got auth.Profile
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.ID != 42 || got.Skills == nil {
					t.Fatalf("unexpected profile: %+v", got)
				}
			}
		})
	}
}

type registrationRepo struct {
	auth.UserRepository
	err    error
	called bool
}

func (repo *registrationRepo) CreateUser(context.Context, string, string, string, string) (int64, error) {
	repo.called = true
	return 42, repo.err
}

func (*registrationRepo) FindCredentialsByUsername(context.Context, string) (int64, string, error) {
	panic("registration test does not look up credentials")
}

func TestLoginRejectsInvalidBody(t *testing.T) {
	const validBody = `{"username":"daria","password":"a long password"}`
	handler := httpapi.New(nil, nil, nil, nil, nil, false).Routes()
	for _, test := range []struct {
		name string
		body string
		code int
	}{
		{"missing fields", `{}`, http.StatusBadRequest},
		{"blank username", `{"username":"  ","password":"a long password"}`, http.StatusBadRequest},
		{"missing password", `{"username":"daria"}`, http.StatusBadRequest},
		{"extra JSON", validBody + `{}`, http.StatusBadRequest},
		{"large body", validBody + strings.Repeat(" ", 8192), http.StatusRequestEntityTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.code || response.Header().Get("Set-Cookie") != "" {
				t.Fatalf("expected status %d and no cookie, got %d", test.code, response.Code)
			}
		})
	}
}

func TestRegisterRoute(t *testing.T) {
	const validBody = `{"name":"Daria","username":"daria","email":"daria@example.com","password":"a long password"}`
	const internalError = "database details"

	tests := []struct {
		name     string
		body     string
		repoErr  error
		wantCode int
		wantSave bool
	}{
		{name: "valid", body: validBody, wantCode: http.StatusCreated, wantSave: true},
		{name: "invalid fields", body: `{}`, wantCode: http.StatusBadRequest},
		{name: "invalid JSON", body: `{"name":`, wantCode: http.StatusBadRequest},
		{name: "unknown field", body: `{"extra":true}`, wantCode: http.StatusBadRequest},
		{name: "extra JSON", body: validBody + `{}`, wantCode: http.StatusBadRequest},
		{name: "large body", body: validBody + strings.Repeat(" ", 8192), wantCode: http.StatusRequestEntityTooLarge},
		{name: "duplicate", body: validBody, repoErr: auth.ErrUserAlreadyExists, wantCode: http.StatusConflict, wantSave: true},
		{name: "storage error", body: validBody, repoErr: errors.New(internalError), wantCode: http.StatusInternalServerError, wantSave: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &registrationRepo{err: test.repoErr}
			handler := httpapi.New(nil, nil, nil, auth.NewService(repo, nil), nil, false).Routes()
			request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != test.wantCode || repo.called != test.wantSave {
				t.Fatalf("status = %d, saved = %t, want %d and %t", response.Code, repo.called, test.wantCode, test.wantSave)
			}
			if test.wantCode == http.StatusCreated && response.Body.String() != `{"id":42}` {
				t.Fatalf("unexpected success body: %s", response.Body)
			}
			if strings.Contains(response.Body.String(), internalError) {
				t.Fatal("response contains internal error details")
			}
		})
	}
}
