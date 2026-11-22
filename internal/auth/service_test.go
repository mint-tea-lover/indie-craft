package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

type userCreatorFunc func(context.Context, string, string, string, string) (int64, error)

func (f userCreatorFunc) CreateUser(ctx context.Context, name, username, email, hash string) (int64, error) {
	return f(ctx, name, username, email, hash)
}

func (userCreatorFunc) FindCredentialsByUsername(context.Context, string) (int64, string, error) {
	panic("registration test does not look up credentials")
}

func TestRegisterSavesNormalizedUserAndSaltedPassword(t *testing.T) {
	input := RegisterInput{
		Name:     "  Дарья  ",
		Username: "  DariaDev  ",
		Email:    "  HelloWorld@Example.COM  ",
		Password: " a password with spaces ",
	}

	var savedHash string
	repo := userCreatorFunc(func(_ context.Context, name, username, email, hash string) (int64, error) {
		if name != "Дарья" || username != "dariadev" || email != "HelloWorld@example.com" {
			t.Fatalf("unexpected fields: %q, %q, %q", name, username, email)
		}
		savedHash = hash
		return 42, nil
	})
	service := NewService(repo, nil)

	id, err := service.Register(t.Context(), input)
	if err != nil || id != 42 {
		t.Fatalf("Register returned (%d, %v), want (42, nil)", id, err)
	}

	match, err := verifyPassword(input.Password, savedHash)
	if err != nil || !match {
		t.Fatalf("verify saved password: match=%t, err=%v", match, err)
	}
}

func TestRegisterRejectsInvalidInputBeforeSaving(t *testing.T) {
	repo := userCreatorFunc(func(context.Context, string, string, string, string) (int64, error) {
		t.Fatal("invalid data reached the repository")
		return 0, nil
	})
	service := NewService(repo, nil)
	input := RegisterInput{
		Name: "Дарья", Username: "dariadev", Email: "daria@example.com", Password: "a long password",
	}
	for _, change := range []func(*RegisterInput){
		func(input *RegisterInput) { input.Name = strings.Repeat("я", 101) },
		func(input *RegisterInput) { input.Username = " \t " },
		func(input *RegisterInput) { input.Email = "Name <daria@example.com>" },
		func(input *RegisterInput) { input.Password = "short" },
	} {
		invalid := input
		change(&invalid)
		if _, err := service.Register(t.Context(), invalid); !errors.Is(err, ErrInvalidRegistration) {
			t.Fatalf("Register returned %v, want ErrInvalidRegistration", err)
		}
	}
}

type credentialsRepo struct {
	userCreatorFunc
	hash string
	err  error
}

func (repo credentialsRepo) FindCredentialsByUsername(context.Context, string) (int64, string, error) {
	return 42, repo.hash, repo.err
}

type sessionStub struct {
	create func(context.Context, int64, string, time.Time) error
	find   func(context.Context, string) (CurrentUser, error)
}

func (stub sessionStub) CreateSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	return stub.create(ctx, userID, tokenHash, expiresAt)
}

func (stub sessionStub) FindActiveUserByTokenHash(ctx context.Context, tokenHash string) (CurrentUser, error) {
	return stub.find(ctx, tokenHash)
}

func TestLoginStoresTokenHash(t *testing.T) {
	const password = "a long test password"
	var storedHash string
	var storedExpiry time.Time
	sessions := sessionStub{create: func(_ context.Context, userID int64, hash string, expiresAt time.Time) error {
		if userID != 42 {
			t.Fatalf("session user ID = %d, want 42", userID)
		}
		storedHash, storedExpiry = hash, expiresAt
		return nil
	}}
	service := NewService(credentialsRepo{hash: hashPassword(password)}, sessions)

	token, expiry, err := service.Login(t.Context(), "daria", password)
	if err != nil {
		t.Fatal(err)
	}
	rawToken, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(rawToken) != 32 {
		t.Fatal("expected a URL-safe token encoding 32 bytes")
	}
	if storedHash != fmt.Sprintf("%x", sha256.Sum256([]byte(token))) {
		t.Fatal("expected the stored value to be the SHA-256 digest of the token")
	}
	if expiry.IsZero() || !expiry.Equal(storedExpiry) {
		t.Fatal("expected the returned expiry to match the stored expiry")
	}
}

func TestLoginSeparatesInvalidCredentialsFromDatabaseErrors(t *testing.T) {
	dbErr := errors.New("database unavailable")
	for _, tc := range []struct {
		name      string
		lookupErr error
		wantErr   error
	}{
		{name: "unknown user", lookupErr: ErrUserNotFound, wantErr: ErrInvalidCredentials},
		{name: "database unavailable", lookupErr: dbErr, wantErr: dbErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := NewService(credentialsRepo{err: tc.lookupErr}, nil)
			token, expiry, err := service.Login(t.Context(), "daria", "a long test password")
			if !errors.Is(err, tc.wantErr) || token != "" || !expiry.IsZero() {
				t.Fatalf("expected no session and error %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCurrentUserLooksUpTokenHash(t *testing.T) {
	const token = "test-session-token"
	wantHash := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
	wantUser := CurrentUser{ID: 42, Name: "Daria", Username: "daria"}

	sessions := sessionStub{find: func(_ context.Context, tokenHash string) (CurrentUser, error) {
		if tokenHash != wantHash {
			t.Fatal("expected the SHA-256 digest of the token")
		}
		return wantUser, nil
	}}
	service := NewService(nil, sessions)

	user, err := service.CurrentUser(t.Context(), token)
	if err != nil || user != wantUser {
		t.Fatalf("CurrentUser returned (%+v, %v), want (%+v, nil)", user, err, wantUser)
	}
}

func TestCurrentUserRejectsEmptyToken(t *testing.T) {
	service := NewService(nil, nil)

	_, err := service.CurrentUser(t.Context(), "")
	if !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("CurrentUser returned %v, want ErrInvalidSession", err)
	}
}
