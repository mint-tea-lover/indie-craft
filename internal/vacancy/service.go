package vacancy

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrPositionNotFound = errors.New("position not found")
	ErrSkillNotFound    = errors.New("skill not found")
	ErrInvalidData      = errors.New("invalid vacancy data")
)

// NUMERIC(12, 2) allows up to ten integer digits and two fractional digits.
var hourlyRatePattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,9})(\.[0-9]{1,2})?$`)

type CreateInput struct {
	PositionID    int64
	Description   string
	HoursPerWeek  int16
	HourlyRateRUB *string
	SkillIDs      []int64
}

type OpenFilters struct {
	SkillIDs        []int64
	MatchUserID     *int64
	PositionID      *int64
	MinHoursPerWeek *int64
	MaxHoursPerWeek *int64
}

type Repository interface {
	Create(ctx context.Context, projectID, ownerID int64, input CreateInput) (Vacancy, error)
	ListOpen(ctx context.Context, filters OpenFilters) ([]ListedVacancy, error)
	ListOpenByProject(ctx context.Context, projectID int64) ([]ListedVacancy, error)
	ListByOwnedProject(ctx context.Context, projectID, ownerID int64) ([]ListedVacancy, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListOpen(ctx context.Context, filters OpenFilters) ([]ListedVacancy, error) {
	minHours, maxHours := filters.MinHoursPerWeek, filters.MaxHoursPerWeek
	switch {
	case filters.PositionID != nil && *filters.PositionID <= 0:
		return nil, fmt.Errorf("%w: position_id must be greater than 0", ErrInvalidData)
	case minHours != nil && (*minHours < 1 || *minHours > 168):
		return nil, fmt.Errorf("%w: min_hours_per_week must be between 1 and 168", ErrInvalidData)
	case maxHours != nil && (*maxHours < 1 || *maxHours > 168):
		return nil, fmt.Errorf("%w: max_hours_per_week must be between 1 and 168", ErrInvalidData)
	case minHours != nil && maxHours != nil && *minHours > *maxHours:
		return nil, fmt.Errorf("%w: min_hours_per_week must not exceed max_hours_per_week", ErrInvalidData)
	}
	for _, id := range filters.SkillIDs {
		if id <= 0 {
			return nil, fmt.Errorf("%w: skill_ids must contain positive IDs", ErrInvalidData)
		}
	}
	return s.repo.ListOpen(ctx, filters)
}

func (s *Service) ListOpenByProject(ctx context.Context, projectID int64) ([]ListedVacancy, error) {
	return s.repo.ListOpenByProject(ctx, projectID)
}

func (s *Service) ListByOwnedProject(ctx context.Context, projectID, ownerID int64) ([]ListedVacancy, error) {
	return s.repo.ListByOwnedProject(ctx, projectID, ownerID)
}

func (s *Service) Create(ctx context.Context, projectID, ownerID int64, input CreateInput) (Vacancy, error) {
	input.Description = strings.TrimSpace(input.Description)
	switch {
	case input.PositionID <= 0:
		return Vacancy{}, fmt.Errorf("%w: position_id must be greater than 0", ErrInvalidData)
	case input.Description == "" || strings.ContainsRune(input.Description, 0):
		return Vacancy{}, fmt.Errorf("%w: description must be non-empty and contain no null bytes", ErrInvalidData)
	case input.HoursPerWeek < 1 || input.HoursPerWeek > 168:
		return Vacancy{}, fmt.Errorf("%w: hours_per_week must be between 1 and 168", ErrInvalidData)
	case input.HourlyRateRUB != nil && !hourlyRatePattern.MatchString(*input.HourlyRateRUB):
		return Vacancy{}, fmt.Errorf("%w: hourly_rate_rub must be between 0 and 9999999999.99 with at most two decimal places", ErrInvalidData)
	}
	seen := make(map[int64]struct{}, len(input.SkillIDs))
	for _, id := range input.SkillIDs {
		if _, exists := seen[id]; id <= 0 || exists {
			return Vacancy{}, fmt.Errorf("%w: skill_ids must contain unique positive IDs", ErrInvalidData)
		}
		seen[id] = struct{}{}
	}
	return s.repo.Create(ctx, projectID, ownerID, input)
}
