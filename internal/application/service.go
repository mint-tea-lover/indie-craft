package application

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrVacancyUnavailable = errors.New("vacancy is unavailable")
	ErrAlreadyApplied     = errors.New("you have already applied to this vacancy")
	ErrInvalidMessage     = errors.New("message must not contain null bytes")
)

type Application struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	VacancyID int64     `json:"vacancy_id"`
	Status    string    `json:"status"`
	Message   *string   `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Repository interface {
	Create(ctx context.Context, vacancyID, userID int64, message *string) (Application, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, vacancyID, userID int64, message string) (Application, error) {
	message = strings.TrimSpace(message)
	if strings.ContainsRune(message, 0) {
		return Application{}, ErrInvalidMessage
	}
	var optionalMessage *string
	if message != "" {
		optionalMessage = &message
	}
	return s.repo.Create(ctx, vacancyID, userID, optionalMessage)
}
