package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/catalog"
)

type CatalogRepository struct {
	pool *pgxpool.Pool
}

func NewCatalogRepository(pool *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{pool: pool}
}

func (repo *CatalogRepository) ListPositions(ctx context.Context) ([]catalog.Item, error) {
	return repo.list(ctx, "SELECT id, name FROM positions ORDER BY id")
}

func (repo *CatalogRepository) ListSkills(ctx context.Context) ([]catalog.Item, error) {
	return repo.list(ctx, "SELECT id, name FROM skills ORDER BY id")
}

func (repo *CatalogRepository) ListGenres(ctx context.Context) ([]catalog.Item, error) {
	return repo.list(ctx, "SELECT id, name FROM genres ORDER BY id")
}

func (repo *CatalogRepository) list(ctx context.Context, query string) ([]catalog.Item, error) {
	rows, err := repo.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (catalog.Item, error) {
		var item catalog.Item
		err := row.Scan(&item.ID, &item.Name)
		return item, err
	})
}
