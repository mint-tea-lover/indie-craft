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

func (repo *ApplicationRepository) ListByApplicant(ctx context.Context, userID int64) ([]application.Application, error) {
	const query = `
		SELECT id, user_id, vacancy_id, status::text, message, created_at, updated_at
		FROM applications
		WHERE user_id = $1
		ORDER BY id DESC`

	rows, err := repo.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]application.Application, 0)
	for rows.Next() {
		item, err := scanApplication(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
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

	item, err := scanApplication(repo.pool.QueryRow(ctx, query, vacancyID, userID, message))
	if errors.Is(err, pgx.ErrNoRows) {
		return application.Application{}, application.ErrVacancyUnavailable
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "applications_user_vacancy_key" {
		return application.Application{}, application.ErrAlreadyApplied
	}
	return item, err
}

func (repo *ApplicationRepository) Review(ctx context.Context, applicationID, ownerID int64, status string) (application.Application, error) {
	const find = `
		SELECT a.user_id, a.status::text, p.id, v.position_id
		FROM applications AS a
		JOIN vacancies AS v ON v.id = a.vacancy_id
		JOIN projects AS p ON p.id = v.project_id
		WHERE a.id = $1 AND p.owner_id = $2
		FOR UPDATE OF a
		FOR SHARE OF p, v`
	const addMember = `
		INSERT INTO project_members (project_id, user_id, position_id)
		VALUES ($1, $2, $3)
		ON CONFLICT ON CONSTRAINT project_members_project_user_key DO NOTHING`
	const update = `
		UPDATE applications
		SET status = $2::text::application_status, updated_at = now()
		WHERE id = $1
		RETURNING id, user_id, vacancy_id, status::text, message, created_at, updated_at`

	var reviewed application.Application
	err := pgx.BeginFunc(ctx, repo.pool, func(tx pgx.Tx) error {
		var userID, projectID, positionID int64
		var currentStatus string
		err := tx.QueryRow(ctx, find, applicationID, ownerID).Scan(&userID, &currentStatus, &projectID, &positionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return application.ErrNotFound
		}
		if err != nil {
			return err
		}
		if currentStatus != application.StatusPending {
			return application.ErrNotPending
		}

		if status == application.StatusAccepted {
			result, err := tx.Exec(ctx, addMember, projectID, userID, positionID)
			if err != nil {
				return err
			}
			if result.RowsAffected() == 0 {
				return application.ErrAlreadyMember
			}
		}

		reviewed, err = scanApplication(tx.QueryRow(ctx, update, applicationID, status))
		return err
	})
	if err != nil {
		return application.Application{}, err
	}
	return reviewed, nil
}

func scanApplication(row pgx.Row) (application.Application, error) {
	var item application.Application
	err := row.Scan(
		&item.ID, &item.UserID, &item.VacancyID, &item.Status, &item.Message, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}
