package vacancy

import "time"

type Skill struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Vacancy struct {
	ID            int64     `json:"id"`
	ProjectID     int64     `json:"project_id"`
	PositionID    int64     `json:"position_id"`
	Description   string    `json:"description"`
	HoursPerWeek  int16     `json:"hours_per_week"`
	HourlyRateRUB *string   `json:"hourly_rate_rub"`
	IsOpen        bool      `json:"is_open"`
	CreatedAt     time.Time `json:"created_at"`
	Skills        []Skill   `json:"skills"`
}

type ListedVacancy struct {
	Vacancy
	PositionName  string  `json:"position_name"`
	MatchedSkills []Skill `json:"matched_skills,omitempty"`
}
