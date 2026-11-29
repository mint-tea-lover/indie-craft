package application

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrVacancyUnavailable = errors.New("vacancy is unavailable")
	ErrAlreadyApplied     = errors.New("you have already applied to this vacancy")
	ErrInvalidMessage     = errors.New("message must not contain null bytes")
)

type Repository interface {
	Create(ctx context.Context, vacancyID, userID int64, message *string) (Application, error)
	ListByOwnedVacancy(ctx context.Context, vacancyID, ownerID int64) ([]ListedApplication, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListByOwnedVacancy(ctx context.Context, vacancyID, ownerID int64) ([]ListedApplication, error) {
	return s.repo.ListByOwnedVacancy(ctx, vacancyID, ownerID)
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
