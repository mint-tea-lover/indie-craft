package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mint-tea-lover/indie-craft/internal/auth"
)

const selectProfile = `
	SELECT u.id, u.name, u.username, u.bio,
	       COALESCE((
	           SELECT json_agg(json_build_object('id', s.id, 'name', s.name) ORDER BY s.id)
	           FROM user_skills AS us
	           JOIN skills AS s ON s.id = us.skill_id
	           WHERE us.user_id = u.id
	       ), '[]'::json)
	FROM users AS u
	WHERE u.id = $1`

func (repo *UserRepository) GetProfile(ctx context.Context, userID int64) (auth.Profile, error) {
	return scanProfile(repo.pool.QueryRow(ctx, selectProfile, userID))
}

func (repo *UserRepository) UpdateProfile(ctx context.Context, userID int64, input auth.UpdateProfileInput) (auth.Profile, error) {
	const update = `
		UPDATE users
		SET name = COALESCE($2::text, name),
		    username = COALESCE($3::text, username),
		    bio = CASE WHEN $4::text IS NULL THEN bio ELSE NULLIF($4::text, '') END
		WHERE id = $1`
	const deleteSkills = `DELETE FROM user_skills WHERE user_id = $1`
	const insertSkills = `
		INSERT INTO user_skills (user_id, skill_id)
		SELECT $1, skill_id FROM unnest($2::bigint[]) AS ids(skill_id)`

	var profile auth.Profile
	err := pgx.BeginFunc(ctx, repo.pool, func(tx pgx.Tx) error {
		// The update locks the user row, including when only skills are replaced.
		result, err := tx.Exec(ctx, update, userID, input.Name, input.Username, input.Bio)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_username_key" {
				return auth.ErrUsernameTaken
			}
			return err
		}
		if result.RowsAffected() == 0 {
			return auth.ErrUserNotFound
		}
		if input.SkillIDs != nil {
			if _, err := tx.Exec(ctx, deleteSkills, userID); err != nil {
				return err
			}
			if len(input.SkillIDs) > 0 {
				if _, err := tx.Exec(ctx, insertSkills, userID, input.SkillIDs); err != nil {
					var pgErr *pgconn.PgError
					if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "user_skills_skill_id_fkey" {
						return auth.ErrSkillNotFound
					}
					return err
				}
			}
		}
		profile, err = scanProfile(tx.QueryRow(ctx, selectProfile, userID))
		return err
	})
	if err != nil {
		return auth.Profile{}, err
	}
	return profile, nil
}

func scanProfile(row pgx.Row) (auth.Profile, error) {
	var profile auth.Profile
	err := row.Scan(&profile.ID, &profile.Name, &profile.Username, &profile.Bio, &profile.Skills)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Profile{}, auth.ErrUserNotFound
	}
	return profile, err
}
