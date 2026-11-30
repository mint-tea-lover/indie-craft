package application

import "time"

const (
	StatusPending  = "pending"
	StatusAccepted = "accepted"
	StatusRejected = "rejected"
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

type ListedApplication struct {
	Application
	ApplicantName     string `json:"applicant_name"`
	ApplicantUsername string `json:"applicant_username"`
}
