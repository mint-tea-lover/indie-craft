package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mint-tea-lover/indie-craft/internal/auth"
)

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool}
}

func (repo *SessionRepository) CreateSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	const query = `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`

	_, err := repo.pool.Exec(ctx, query, userID, tokenHash, expiresAt)
	return err
}

func (repo *SessionRepository) FindActiveUserByTokenHash(
	ctx context.Context,
	tokenHash string,
) (auth.CurrentUser, error) {
	const query = `
		SELECT u.id, u.name, u.username
		FROM sessions AS s
		JOIN users AS u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`

	var user auth.CurrentUser
	err := repo.pool.QueryRow(ctx, query, tokenHash).
		Scan(&user.ID, &user.Name, &user.Username)

	if errors.Is(err, pgx.ErrNoRows) {
		return auth.CurrentUser{}, auth.ErrInvalidSession
	}
	return user, err
}

func (repo *SessionRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	const query = `DELETE FROM sessions WHERE token_hash = $1`
	_, err := repo.pool.Exec(ctx, query, tokenHash)
	return err
}
