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
	ErrNotFound         = errors.New("vacancy not found")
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

type UpdateInput struct {
	PositionID    *int64
	Description   *string
	HoursPerWeek  *int16
	HourlyRateRUB *string
	SetHourlyRate bool
	SkillIDs      []int64
	IsOpen        *bool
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
	Update(ctx context.Context, vacancyID, ownerID int64, input UpdateInput) (Vacancy, error)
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
	if err := validateFields(&input.PositionID, &input.Description, &input.HoursPerWeek, input.HourlyRateRUB, input.SkillIDs); err != nil {
		return Vacancy{}, err
	}
	return s.repo.Create(ctx, projectID, ownerID, input)
}

func (s *Service) Update(ctx context.Context, vacancyID, ownerID int64, input UpdateInput) (Vacancy, error) {
	if input.PositionID == nil && input.Description == nil && input.HoursPerWeek == nil &&
		!input.SetHourlyRate && input.SkillIDs == nil && input.IsOpen == nil {
		return Vacancy{}, fmt.Errorf("%w: provide at least one field to update", ErrInvalidData)
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		input.Description = &description
	}
	if err := validateFields(input.PositionID, input.Description, input.HoursPerWeek, input.HourlyRateRUB, input.SkillIDs); err != nil {
		return Vacancy{}, err
	}
	return s.repo.Update(ctx, vacancyID, ownerID, input)
}

func validateFields(positionID *int64, description *string, hours *int16, rate *string, skillIDs []int64) error {
	switch {
	case positionID != nil && *positionID <= 0:
		return fmt.Errorf("%w: position_id must be greater than 0", ErrInvalidData)
	case description != nil && (*description == "" || strings.ContainsRune(*description, 0)):
		return fmt.Errorf("%w: description must be non-empty and contain no null bytes", ErrInvalidData)
	case hours != nil && (*hours < 1 || *hours > 168):
		return fmt.Errorf("%w: hours_per_week must be between 1 and 168", ErrInvalidData)
	case rate != nil && !hourlyRatePattern.MatchString(*rate):
		return fmt.Errorf("%w: hourly_rate_rub must be between 0 and 9999999999.99 with at most two decimal places", ErrInvalidData)
	}
	seen := make(map[int64]struct{}, len(skillIDs))
	for _, id := range skillIDs {
		if _, exists := seen[id]; id <= 0 || exists {
			return fmt.Errorf("%w: skill_ids must contain unique positive IDs", ErrInvalidData)
		}
		seen[id] = struct{}{}
	}
	return nil
}
