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
	GetByID(ctx context.Context, id int64) (Project, error)
	Create(ctx context.Context, ownerID int64, input CreateInput) (Project, error)
}

type CreateInput struct {
	Name        string
	Description string
	GenreID     int64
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

func (s *Service) GetByID(ctx context.Context, id int64) (Project, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, ownerID int64, input CreateInput) (Project, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)

	switch {
	case name == "" || utf8.RuneCountInString(name) > 150 || strings.ContainsRune(name, 0):
		return Project{}, fmt.Errorf("%w: name must contain 1 to 150 characters and no null bytes", ErrInvalidProjectData)
	case description == "" || utf8.RuneCountInString(description) > 1000 || strings.ContainsRune(description, 0):
		return Project{}, fmt.Errorf("%w: description must contain 1 to 1000 characters and no null bytes", ErrInvalidProjectData)
	case input.GenreID <= 0:
		return Project{}, fmt.Errorf("%w: genre_id must be greater than 0", ErrInvalidProjectData)
	}

	return s.repo.Create(ctx, ownerID, CreateInput{Name: name, Description: description, GenreID: input.GenreID})

}
