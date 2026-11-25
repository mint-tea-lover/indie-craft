package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/vacancy"
)

type VacancyRepository struct {
	pool *pgxpool.Pool
}

func NewVacancyRepository(pool *pgxpool.Pool) *VacancyRepository {
	return &VacancyRepository{pool: pool}
}

func (repo *VacancyRepository) Create(ctx context.Context, projectID, ownerID int64, input vacancy.CreateInput) (vacancy.Vacancy, error) {
	const query = `
		INSERT INTO vacancies (project_id, position_id, description, hours_per_week, hourly_rate_rub)
		SELECT id, $3::bigint, $4::text, $5::smallint, $6::text::numeric
		FROM projects
		WHERE id = $1 AND owner_id = $2
		RETURNING id, project_id, position_id, description, hours_per_week,
		          hourly_rate_rub::text, is_open, created_at`

	var created vacancy.Vacancy
	err := repo.pool.QueryRow(ctx, query, projectID, ownerID, input.PositionID,
		input.Description, input.HoursPerWeek, input.HourlyRateRUB).Scan(
		&created.ID, &created.ProjectID, &created.PositionID, &created.Description,
		&created.HoursPerWeek, &created.HourlyRateRUB, &created.IsOpen, &created.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return vacancy.Vacancy{}, vacancy.ErrProjectNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "vacancies_position_id_fkey" {
		return vacancy.Vacancy{}, vacancy.ErrPositionNotFound
	}
	return created, err
}
