package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/application"
)

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(pool *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{pool: pool}
}

func (repo *ApplicationRepository) ListByOwnedVacancy(ctx context.Context, vacancyID, ownerID int64) ([]application.ListedApplication, error) {
	const query = `
		SELECT a.id, a.user_id, a.status::text, a.message, a.created_at, a.updated_at,
		       u.name, u.username
		FROM vacancies AS v
		JOIN projects AS p ON p.id = v.project_id
		LEFT JOIN applications AS a ON a.vacancy_id = v.id
		LEFT JOIN users AS u ON u.id = a.user_id
		WHERE v.id = $1 AND p.owner_id = $2
		ORDER BY a.id`

	rows, err := repo.pool.Query(ctx, query, vacancyID, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]application.ListedApplication, 0)
	vacancyFound := false
	for rows.Next() {
		vacancyFound = true
		var (
			id, userID                      *int64
			status, message, name, username *string
			createdAt, updatedAt            *time.Time
		)
		if err := rows.Scan(&id, &userID, &status, &message, &createdAt, &updatedAt, &name, &username); err != nil {
			return nil, err
		}
		// An owned vacancy with no applications still yields one row
		if id == nil {
			continue
		}
		items = append(items, application.ListedApplication{
			Application: application.Application{
				ID: *id, UserID: *userID, VacancyID: vacancyID, Status: *status,
				Message: message, CreatedAt: *createdAt, UpdatedAt: *updatedAt,
			},
			ApplicantName: *name, ApplicantUsername: *username,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !vacancyFound {
		return nil, application.ErrVacancyUnavailable
	}
	return items, nil
}

func (repo *ApplicationRepository) Create(ctx context.Context, vacancyID, userID int64, message *string) (application.Application, error) {
	const query = `
		INSERT INTO applications (vacancy_id, user_id, message)
		SELECT v.id, $2::bigint, $3::text
		FROM vacancies AS v
		JOIN projects AS p ON p.id = v.project_id
		WHERE v.id = $1 AND v.is_open AND p.status <> 'archived' AND p.owner_id <> $2
		FOR SHARE OF p, v
		RETURNING id, user_id, vacancy_id, status::text, message, created_at, updated_at`

	var item application.Application
	err := repo.pool.QueryRow(ctx, query, vacancyID, userID, message).Scan(
		&item.ID, &item.UserID, &item.VacancyID, &item.Status, &item.Message, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.Application{}, application.ErrVacancyUnavailable
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "applications_user_vacancy_key" {
		return application.Application{}, application.ErrAlreadyApplied
	}
	return item, err
}
