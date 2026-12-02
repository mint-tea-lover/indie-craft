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

const vacancySkills = `COALESCE((
		SELECT json_agg(json_build_object('id', s.id, 'name', s.name) ORDER BY s.id)
		FROM vacancy_skills AS vs
		JOIN skills AS s ON s.id = vs.skill_id
		WHERE vs.vacancy_id = v.id
	), '[]'::json)`

const listedVacancyColumns = `v.id, v.position_id, pos.name, v.description, v.hours_per_week,
		v.hourly_rate_rub::text, v.is_open, v.created_at, ` + vacancySkills

const listVacanciesSelect = `SELECT ` + listedVacancyColumns + ` FROM projects AS p`

const insertVacancySkills = `
	INSERT INTO vacancy_skills (vacancy_id, skill_id)
	SELECT $1::bigint, skill_id FROM unnest($2::bigint[]) AS ids(skill_id)`

const selectVacancySkills = `SELECT ` + vacancySkills + ` FROM vacancies AS v WHERE v.id = $1`

func (repo *VacancyRepository) ListOpen(ctx context.Context, filters vacancy.OpenFilters) ([]vacancy.ListedVacancy, error) {
	const query = `SELECT ` + listedVacancyColumns + `, v.project_id, matches.skills
		FROM vacancies AS v
		JOIN projects AS p ON p.id = v.project_id
		JOIN positions AS pos ON pos.id = v.position_id
		CROSS JOIN LATERAL (
			SELECT count(*) AS skill_count,
			       COALESCE(json_agg(json_build_object('id', s.id, 'name', s.name) ORDER BY s.id), '[]'::json) AS skills
			FROM vacancy_skills AS vs
			JOIN skills AS s ON s.id = vs.skill_id
			WHERE vs.vacancy_id = v.id
			  AND (vs.skill_id = ANY($4::bigint[]) OR EXISTS (
				SELECT 1 FROM user_skills AS us
				WHERE us.user_id = $5::bigint AND us.skill_id = vs.skill_id
			  ))
		) AS matches
		WHERE v.is_open AND p.status <> 'archived'
		  AND ($1::bigint IS NULL OR v.position_id = $1)
		  AND ($2::bigint IS NULL OR v.hours_per_week >= $2)
		  AND ($3::bigint IS NULL OR v.hours_per_week <= $3)
		  AND ((COALESCE(cardinality($4::bigint[]), 0) = 0 AND $5::bigint IS NULL) OR matches.skill_count > 0)
		ORDER BY matches.skill_count DESC, v.id DESC`
	rows, err := repo.pool.Query(ctx, query, filters.PositionID, filters.MinHoursPerWeek, filters.MaxHoursPerWeek,
		filters.SkillIDs, filters.MatchUserID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (vacancy.ListedVacancy, error) {
		var item vacancy.ListedVacancy
		err := row.Scan(&item.ID, &item.PositionID, &item.PositionName, &item.Description,
			&item.HoursPerWeek, &item.HourlyRateRUB, &item.IsOpen, &item.CreatedAt, &item.Skills, &item.ProjectID, &item.MatchedSkills)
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
			skills                             []vacancy.Skill
		)
		if err := rows.Scan(&id, &positionID, &positionName, &description, &hoursPerWeek, &rateRUB, &isOpen, &createdAt, &skills); err != nil {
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
				Skills: skills,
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

	created := vacancy.Vacancy{Skills: []vacancy.Skill{}}
	err := pgx.BeginFunc(ctx, repo.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, query, projectID, ownerID, input.PositionID,
			input.Description, input.HoursPerWeek, input.HourlyRateRUB).Scan(
			&created.ID, &created.ProjectID, &created.PositionID, &created.Description,
			&created.HoursPerWeek, &created.HourlyRateRUB, &created.IsOpen, &created.CreatedAt,
		)
		if err != nil || len(input.SkillIDs) == 0 {
			return err
		}
		if _, err := tx.Exec(ctx, insertVacancySkills, created.ID, input.SkillIDs); err != nil {
			return err
		}
		return tx.QueryRow(ctx, selectVacancySkills, created.ID).Scan(&created.Skills)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return vacancy.Vacancy{}, vacancy.ErrProjectNotFound
	}
	if err != nil {
		return vacancy.Vacancy{}, vacancyWriteError(err)
	}
	return created, nil
}

func (repo *VacancyRepository) Update(ctx context.Context, vacancyID, ownerID int64, input vacancy.UpdateInput) (vacancy.Vacancy, error) {
	const update = `
		UPDATE vacancies AS v
		SET position_id = COALESCE($3::bigint, v.position_id),
		    description = COALESCE($4::text, v.description),
		    hours_per_week = COALESCE($5::smallint, v.hours_per_week),
		    hourly_rate_rub = CASE WHEN $6::boolean THEN $7::text::numeric ELSE v.hourly_rate_rub END,
		    is_open = COALESCE($8::boolean, v.is_open)
		FROM projects AS p
		WHERE v.id = $1 AND p.id = v.project_id AND p.owner_id = $2
		RETURNING v.id, v.project_id, v.position_id, v.description, v.hours_per_week,
		          v.hourly_rate_rub::text, v.is_open, v.created_at`
	const deleteSkills = `DELETE FROM vacancy_skills WHERE vacancy_id = $1`

	var updated vacancy.Vacancy
	err := pgx.BeginFunc(ctx, repo.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, update, vacancyID, ownerID, input.PositionID, input.Description,
			input.HoursPerWeek, input.SetHourlyRate, input.HourlyRateRUB, input.IsOpen).Scan(
			&updated.ID, &updated.ProjectID, &updated.PositionID, &updated.Description,
			&updated.HoursPerWeek, &updated.HourlyRateRUB, &updated.IsOpen, &updated.CreatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return vacancy.ErrNotFound
		}
		if err != nil {
			return err
		}
		if input.SkillIDs != nil {
			if _, err := tx.Exec(ctx, deleteSkills, vacancyID); err != nil {
				return err
			}
			if len(input.SkillIDs) > 0 {
				if _, err := tx.Exec(ctx, insertVacancySkills, vacancyID, input.SkillIDs); err != nil {
					return err
				}
			}
		}
		return tx.QueryRow(ctx, selectVacancySkills, vacancyID).Scan(&updated.Skills)
	})
	if err != nil {
		return vacancy.Vacancy{}, vacancyWriteError(err)
	}
	return updated, nil
}

func vacancyWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		switch pgErr.ConstraintName {
		case "vacancies_position_id_fkey":
			return vacancy.ErrPositionNotFound
		case "vacancy_skills_skill_id_fkey":
			return vacancy.ErrSkillNotFound
		}
	}
	return err
}
