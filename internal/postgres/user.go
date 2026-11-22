package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/auth"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

var _ auth.UserRepository = (*UserRepository)(nil)

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (repo *UserRepository) CreateUser(ctx context.Context, name, username, email, passwordHash string) (int64, error) {
	const query = `
		INSERT INTO users (name, username, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	var id int64
	err := repo.pool.QueryRow(ctx, query, name, username, email, passwordHash).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "users_username_key", "users_email_key":
				return 0, auth.ErrUserAlreadyExists
			}
		}
		return 0, fmt.Errorf("insert user: %w", err)
	}

	return id, nil
}

func (repo *UserRepository) FindCredentialsByUsername(ctx context.Context, username string) (userID int64, passwordHash string, err error) {
	const query = `
		SELECT id, password_hash
		FROM users
		WHERE username = $1;`

	err = repo.pool.QueryRow(ctx, query, username).Scan(&userID, &passwordHash)

	if errors.Is(err, pgx.ErrNoRows) {
		return userID, passwordHash, auth.ErrUserNotFound
	}

	return userID, passwordHash, err
}
