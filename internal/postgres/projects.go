package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type ProjectRepository struct {
	pool *pgxpool.Pool
}

const projectColumns = "id, owner_id, genre_id, name, description, status::text, created_at, updated_at"

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

func (repo *ProjectRepository) List(
	ctx context.Context,
) ([]project.Project, error) {
	return repo.list(ctx, "SELECT "+projectColumns+" FROM projects WHERE status <> 'archived' ORDER BY id")
}

func (repo *ProjectRepository) ListByOwner(ctx context.Context, ownerID int64) ([]project.Project, error) {
	return repo.list(ctx, "SELECT "+projectColumns+" FROM projects WHERE owner_id = $1 ORDER BY id", ownerID)
}

func (repo *ProjectRepository) list(ctx context.Context, query string, args ...any) ([]project.Project, error) {
	rows, err := repo.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]project.Project, 0)
	for rows.Next() {
		item, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}

func (repo *ProjectRepository) GetByID(
	ctx context.Context,
	id int64,
) (project.Project, error) {
	row := repo.pool.QueryRow(ctx,
		"SELECT "+projectColumns+" FROM projects WHERE id = $1 AND status <> 'archived'",
		id,
	)
	return scanProjectOrNotFound(row)
}

func (repo *ProjectRepository) GetByOwner(ctx context.Context, projectID, ownerID int64) (project.Project, error) {
	row := repo.pool.QueryRow(ctx,
		"SELECT "+projectColumns+" FROM projects WHERE id = $1 AND owner_id = $2",
		projectID, ownerID,
	)
	return scanProjectOrNotFound(row)
}

func scanProjectOrNotFound(row pgx.Row) (project.Project, error) {
	item, err := scanProject(row)

	if errors.Is(err, pgx.ErrNoRows) {
		return project.Project{}, project.ErrNotFound
	}

	return item, err
}

func (repo *ProjectRepository) Create(ctx context.Context, ownerID int64, input project.ProjectInput) (project.Project, error) {
	const query = `
		INSERT INTO projects (owner_id, genre_id, name, description)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + projectColumns

	row := repo.pool.QueryRow(ctx, query, ownerID, input.GenreID, input.Name, input.Description)
	created, err := scanProject(row)
	return created, projectWriteError(err)
}

func (repo *ProjectRepository) Update(ctx context.Context, projectID, ownerID int64, input project.UpdateInput) (project.Project, error) {
	const query = `
		UPDATE projects
		SET name = COALESCE($3::text, name),
		    description = COALESCE($4::text, description),
		    genre_id = COALESCE($5::bigint, genre_id),
		    status = COALESCE($6::text::project_status, status),
		    updated_at = now()
		WHERE id = $1 AND owner_id = $2
		RETURNING ` + projectColumns

	row := repo.pool.QueryRow(ctx, query, projectID, ownerID, input.Name, input.Description, input.GenreID, input.Status)
	updated, err := scanProjectOrNotFound(row)
	return updated, projectWriteError(err)
}

func projectWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "projects_genre_id_fkey" {
		return project.ErrGenreNotFound
	}
	return err
}

func scanProject(row pgx.Row) (project.Project, error) {
	var item project.Project
	err := row.Scan(
		&item.ID,
		&item.OwnerID,
		&item.GenreID,
		&item.Name,
		&item.Description,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	return item, err
}
