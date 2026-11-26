package postgres

import (
	"context"
	"errors"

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
