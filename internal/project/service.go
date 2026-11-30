package project

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var (
	ErrNotFound           = errors.New("project not found")
	ErrGenreNotFound      = errors.New("genre not found")
	ErrInvalidProjectData = errors.New("invalid project data")
)

type Repository interface {
	List(ctx context.Context) ([]Project, error)
	ListByOwner(ctx context.Context, ownerID int64) ([]Project, error)
	ListMembers(ctx context.Context, projectID, viewerID int64) ([]Member, error)
	GetByID(ctx context.Context, id int64) (Project, error)
	GetByOwner(ctx context.Context, projectID, ownerID int64) (Project, error)
	Create(ctx context.Context, ownerID int64, input ProjectInput) (Project, error)
	Update(ctx context.Context, projectID, ownerID int64, input UpdateInput) (Project, error)
}

type ProjectInput struct {
	Name        string
	Description string
	GenreID     int64
}

type UpdateInput struct {
	Name        *string
	Description *string
	GenreID     *int64
	Status      *Status
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]Project, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListByOwner(ctx context.Context, ownerID int64) ([]Project, error) {
	return s.repo.ListByOwner(ctx, ownerID)
}

func (s *Service) ListMembers(ctx context.Context, projectID, viewerID int64) ([]Member, error) {
	return s.repo.ListMembers(ctx, projectID, viewerID)
}

func (s *Service) GetByID(ctx context.Context, id int64) (Project, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) GetByOwner(ctx context.Context, projectID, ownerID int64) (Project, error) {
	return s.repo.GetByOwner(ctx, projectID, ownerID)
}

func (s *Service) Create(ctx context.Context, ownerID int64, input ProjectInput) (Project, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)

	switch {
	case invalidProjectText(name, 150):
		return Project{}, projectTextError("name", 150)
	case invalidProjectText(description, 1000):
		return Project{}, projectTextError("description", 1000)
	case input.GenreID <= 0:
		return Project{}, fmt.Errorf("%w: genre_id must be greater than 0", ErrInvalidProjectData)
	}

	return s.repo.Create(ctx, ownerID, ProjectInput{Name: name, Description: description, GenreID: input.GenreID})
}

func (s *Service) Update(ctx context.Context, projectID, ownerID int64, input UpdateInput) (Project, error) {
	if input.Name == nil && input.Description == nil && input.GenreID == nil && input.Status == nil {
		return Project{}, fmt.Errorf("%w: provide at least one field to update", ErrInvalidProjectData)
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if invalidProjectText(name, 150) {
			return Project{}, projectTextError("name", 150)
		}
		input.Name = &name
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		if invalidProjectText(description, 1000) {
			return Project{}, projectTextError("description", 1000)
		}
		input.Description = &description
	}
	if input.GenreID != nil && *input.GenreID <= 0 {
		return Project{}, fmt.Errorf("%w: genre_id must be greater than 0", ErrInvalidProjectData)
	}
	if input.Status != nil {
		switch *input.Status {
		case StatusActive, StatusCompleted, StatusArchived:
		default:
			return Project{}, fmt.Errorf("%w: status must be active, completed or archived", ErrInvalidProjectData)
		}
	}

	return s.repo.Update(ctx, projectID, ownerID, input)
}

func invalidProjectText(value string, maxLength int) bool {
	return value == "" || utf8.RuneCountInString(value) > maxLength || strings.ContainsRune(value, 0)
}

func projectTextError(field string, maxLength int) error {
	return fmt.Errorf("%w: %s must contain 1 to %d characters and no null bytes", ErrInvalidProjectData, field, maxLength)
}
