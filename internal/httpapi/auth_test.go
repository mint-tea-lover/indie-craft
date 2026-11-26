package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mint-tea-lover/indie-craft/internal/auth"
	"github.com/mint-tea-lover/indie-craft/internal/httpapi"
)

type registrationRepo struct {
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
	handler := httpapi.New(nil, nil, nil, nil, false).Routes()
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
			handler := httpapi.New(nil, nil, nil, auth.NewService(repo, nil), false).Routes()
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
