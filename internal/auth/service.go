package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalidRegistration = errors.New("invalid registration data")
	ErrUserAlreadyExists   = errors.New("username or email is already registered")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid username or password")
	ErrInvalidSession      = errors.New("invalid or expired session")
)

type Service struct {
	repo     UserRepository
	sessions SessionStorage
}

type UserRepository interface {
	CreateUser(ctx context.Context, name, username, email, passwordHash string) (int64, error)
	FindCredentialsByUsername(ctx context.Context, username string) (userID int64, passwordHash string, err error)
	GetProfile(ctx context.Context, userID int64) (Profile, error)
	UpdateProfile(ctx context.Context, userID int64, input UpdateProfileInput) (Profile, error)
}

type SessionStorage interface {
	CreateSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	FindActiveUserByTokenHash(ctx context.Context, tokenHash string) (CurrentUser, error)
	DeleteSession(ctx context.Context, tokenHash string) error
}

func NewService(repo UserRepository, sessions SessionStorage) *Service {
	return &Service{repo: repo, sessions: sessions}
}

type RegisterInput struct {
	Name     string
	Username string
	Email    string
	Password string
}

type CurrentUser struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (int64, error) {
	name := strings.TrimSpace(input.Name)
	if !validProfileText(name, 100) {
		return 0, fmt.Errorf("%w: name must contain 1 to 100 characters and no null bytes", ErrInvalidRegistration)
	}

	username := normalizeUsername(input.Username)
	if !validProfileText(username, 50) {
		return 0, fmt.Errorf("%w: username must contain 1 to 50 characters and no null bytes", ErrInvalidRegistration)
	}

	email := strings.TrimSpace(input.Email)
	if len(email) > 254 {
		return 0, fmt.Errorf("%w: email must be at most 254 bytes", ErrInvalidRegistration)
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return 0, fmt.Errorf("%w: email must be a valid address", ErrInvalidRegistration)
	}
	at := strings.LastIndexByte(email, '@')
	email = email[:at+1] + strings.ToLower(email[at+1:])

	passwordLength := utf8.RuneCountInString(input.Password)
	if passwordLength < 15 || passwordLength > 128 || strings.TrimSpace(input.Password) == "" {
		return 0, fmt.Errorf("%w: password must contain 15 to 128 characters and cannot be blank", ErrInvalidRegistration)
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	passwordHash := hashPassword(input.Password)
	return s.repo.CreateUser(ctx, name, username, email, passwordHash)
}

func (s *Service) Login(ctx context.Context, username, password string) (string, time.Time, error) {
	const sessionTTL = 24 * time.Hour

	normalizedUsername := normalizeUsername(username)
	userID, passwordHash, err := s.repo.FindCredentialsByUsername(ctx, normalizedUsername)
	if errors.Is(err, ErrUserNotFound) {
		return "", time.Time{}, ErrInvalidCredentials
	}
	if err != nil {
		return "", time.Time{}, fmt.Errorf("look up login credentials: %w", err)
	}

	match, err := verifyPassword(password, passwordHash)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("verify password: %w", err)
	}
	if !match {
		return "", time.Time{}, ErrInvalidCredentials
	}

	var tokenBytes [32]byte
	rand.Read(tokenBytes[:])
	token := base64.RawURLEncoding.EncodeToString(tokenBytes[:])
	expiresAt := time.Now().Add(sessionTTL)

	if err := s.sessions.CreateSession(ctx, userID, hashSessionToken(token), expiresAt); err != nil {
		return "", time.Time{}, fmt.Errorf("create login session: %w", err)
	}

	return token, expiresAt, nil
}

func (s *Service) CurrentUser(ctx context.Context, token string) (CurrentUser, error) {
	if token == "" {
		return CurrentUser{}, ErrInvalidSession
	}
	return s.sessions.FindActiveUserByTokenHash(ctx, hashSessionToken(token))
}

func hashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.sessions.DeleteSession(ctx, hashSessionToken(token))
}
