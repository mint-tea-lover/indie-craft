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
	ErrNotFound           = errors.New("application not found")
	ErrInvalidDecision    = errors.New("status must be accepted or rejected")
	ErrNotPending         = errors.New("only pending applications can be reviewed")
	ErrAlreadyMember      = errors.New("applicant is already a member of this project")
)

type Repository interface {
	Create(ctx context.Context, vacancyID, userID int64, message *string) (Application, error)
	ListByOwnedVacancy(ctx context.Context, vacancyID, ownerID int64) ([]ListedApplication, error)
	ListByApplicant(ctx context.Context, userID int64) ([]Application, error)
	Review(ctx context.Context, applicationID, ownerID int64, status string) (Application, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Review(ctx context.Context, applicationID, ownerID int64, status string) (Application, error) {
	switch status {
	case StatusAccepted, StatusRejected:
		return s.repo.Review(ctx, applicationID, ownerID, status)
	default:
		return Application{}, ErrInvalidDecision
	}
}

func (s *Service) ListByOwnedVacancy(ctx context.Context, vacancyID, ownerID int64) ([]ListedApplication, error) {
	return s.repo.ListByOwnedVacancy(ctx, vacancyID, ownerID)
}

func (s *Service) ListByApplicant(ctx context.Context, userID int64) ([]Application, error) {
	return s.repo.ListByApplicant(ctx, userID)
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
