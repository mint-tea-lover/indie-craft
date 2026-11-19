package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/project"
)

type ProjectRepository struct {
	pool *pgxpool.Pool
}

func NewProjectRepository(pool *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{pool: pool}
}

func (repo *ProjectRepository) List(
	ctx context.Context,
) ([]project.Project, error) {
	rows, err := repo.pool.Query(ctx, "SELECT id, name FROM projects ORDER BY id")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]project.Project, 0)
	for rows.Next() {
		var item project.Project
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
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
	var item project.Project

	err := repo.pool.QueryRow(ctx,
		"SELECT id, name FROM projects WHERE id = $1",
		id,
	).Scan(&item.ID, &item.Name)

	if errors.Is(err, pgx.ErrNoRows) {
		return project.Project{}, project.ErrNotFound
	}

	return item, err
}
