package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalidProfile = errors.New("invalid profile data")
	ErrUsernameTaken  = errors.New("username is already registered")
	ErrSkillNotFound  = errors.New("skill not found")
)

type Skill struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Profile struct {
	CurrentUser
	Bio    *string `json:"bio"`
	Skills []Skill `json:"skills"`
}

type UpdateProfileInput struct {
	Name     *string
	Username *string
	Bio      *string
	SkillIDs []int64
}

func (s *Service) GetProfile(ctx context.Context, userID int64) (Profile, error) {
	return s.repo.GetProfile(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID int64, input UpdateProfileInput) (Profile, error) {
	if input.Name == nil && input.Username == nil && input.Bio == nil && input.SkillIDs == nil {
		return Profile{}, fmt.Errorf("%w: provide at least one field to update", ErrInvalidProfile)
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if !validProfileText(name, 100) {
			return Profile{}, fmt.Errorf("%w: name must contain 1 to 100 characters and no null bytes", ErrInvalidProfile)
		}
		input.Name = &name
	}
	if input.Username != nil {
		username := normalizeUsername(*input.Username)
		if !validProfileText(username, 50) {
			return Profile{}, fmt.Errorf("%w: username must contain 1 to 50 characters and no null bytes", ErrInvalidProfile)
		}
		input.Username = &username
	}
	if input.Bio != nil {
		bio := strings.TrimSpace(*input.Bio)
		if utf8.RuneCountInString(bio) > 2000 || strings.ContainsRune(bio, 0) {
			return Profile{}, fmt.Errorf("%w: bio must contain at most 2000 characters and no null bytes", ErrInvalidProfile)
		}
		input.Bio = &bio
	}
	seen := make(map[int64]struct{}, len(input.SkillIDs))
	for _, id := range input.SkillIDs {
		if _, exists := seen[id]; id <= 0 || exists {
			return Profile{}, fmt.Errorf("%w: skill_ids must contain unique positive IDs", ErrInvalidProfile)
		}
		seen[id] = struct{}{}
	}
	return s.repo.UpdateProfile(ctx, userID, input)
}

func normalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func validProfileText(value string, maxLength int) bool {
	return value != "" && utf8.RuneCountInString(value) <= maxLength && !strings.ContainsRune(value, 0)
}
