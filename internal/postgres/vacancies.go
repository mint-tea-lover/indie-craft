package postgres

import (
	"context"
	"errors"
	"time"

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

const listedVacancyColumns = `v.id, v.position_id, pos.name, v.description, v.hours_per_week,
		v.hourly_rate_rub::text, v.is_open, v.created_at`

const listVacanciesSelect = `SELECT ` + listedVacancyColumns + ` FROM projects AS p`

func (repo *VacancyRepository) ListOpen(ctx context.Context) ([]vacancy.ListedVacancy, error) {
	const query = `SELECT ` + listedVacancyColumns + `, v.project_id
		FROM vacancies AS v
		JOIN projects AS p ON p.id = v.project_id
		JOIN positions AS pos ON pos.id = v.position_id
		WHERE v.is_open AND p.status <> 'archived'
		ORDER BY v.id DESC`
	rows, err := repo.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (vacancy.ListedVacancy, error) {
		var item vacancy.ListedVacancy
		err := row.Scan(&item.ID, &item.PositionID, &item.PositionName, &item.Description,
			&item.HoursPerWeek, &item.HourlyRateRUB, &item.IsOpen, &item.CreatedAt, &item.ProjectID)
		return item, err
	})
}

func (repo *VacancyRepository) ListOpenByProject(ctx context.Context, projectID int64) ([]vacancy.ListedVacancy, error) {
	const query = listVacanciesSelect + `
		LEFT JOIN vacancies AS v ON v.project_id = p.id AND v.is_open
		LEFT JOIN positions AS pos ON pos.id = v.position_id
		WHERE p.id = $1 AND p.status <> 'archived'
		ORDER BY v.id`
	return repo.listByProject(ctx, projectID, query)
}

func (repo *VacancyRepository) ListByOwnedProject(ctx context.Context, projectID, ownerID int64) ([]vacancy.ListedVacancy, error) {
	const query = listVacanciesSelect + `
		LEFT JOIN vacancies AS v ON v.project_id = p.id
		LEFT JOIN positions AS pos ON pos.id = v.position_id
		WHERE p.id = $1 AND p.owner_id = $2
		ORDER BY v.id`
	return repo.listByProject(ctx, projectID, query, ownerID)
}

func (repo *VacancyRepository) listByProject(ctx context.Context, projectID int64, query string, args ...any) ([]vacancy.ListedVacancy, error) {
	rows, err := repo.pool.Query(ctx, query, append([]any{projectID}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]vacancy.ListedVacancy, 0)
	projectFound := false
	for rows.Next() {
		projectFound = true
		var (
			id, positionID                     *int64
			positionName, description, rateRUB *string
			hoursPerWeek                       *int16
			isOpen                             *bool
			createdAt                          *time.Time
		)
		if err := rows.Scan(&id, &positionID, &positionName, &description, &hoursPerWeek, &rateRUB, &isOpen, &createdAt); err != nil {
			return nil, err
		}
		// A project with no matching vacancies still yields one row.
		if id == nil {
			continue
		}
		items = append(items, vacancy.ListedVacancy{
			Vacancy: vacancy.Vacancy{
				ID: *id, ProjectID: projectID, PositionID: *positionID, Description: *description,
				HoursPerWeek: *hoursPerWeek, HourlyRateRUB: rateRUB, IsOpen: *isOpen, CreatedAt: *createdAt,
			},
			PositionName: *positionName,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !projectFound {
		return nil, vacancy.ErrProjectNotFound
	}
	return items, nil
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
