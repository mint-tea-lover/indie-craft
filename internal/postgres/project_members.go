package postgres

import (
	"context"
	"time"

	"github.com/mint-tea-lover/indie-craft/internal/project"
)

func (repo *ProjectRepository) ListMembers(ctx context.Context, projectID, viewerID int64) ([]project.Member, error) {
	const query = `
		SELECT m.user_id, u.name, u.username, m.position_id, pos.name, m.joined_at
		FROM projects AS p
		LEFT JOIN project_members AS m ON m.project_id = p.id
		LEFT JOIN users AS u ON u.id = m.user_id
		LEFT JOIN positions AS pos ON pos.id = m.position_id
		WHERE p.id = $1 AND (
			p.owner_id = $2 OR (p.status <> 'archived' AND EXISTS (
				SELECT 1
				FROM project_members AS viewer
				WHERE viewer.project_id = p.id AND viewer.user_id = $2
			))
		)
		ORDER BY m.id`

	rows, err := repo.pool.Query(ctx, query, projectID, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]project.Member, 0)
	visible := false
	for rows.Next() {
		visible = true
		var (
			userID, positionID           *int64
			name, username, positionName *string
			joinedAt                     *time.Time
		)
		if err := rows.Scan(&userID, &name, &username, &positionID, &positionName, &joinedAt); err != nil {
			return nil, err
		}
		// LEFT JOIN keeps visible projects with no members in the result.
		if userID == nil {
			continue
		}

		members = append(members, project.Member{
			UserID: *userID, Name: *name, Username: *username, PositionID: *positionID,
			PositionName: *positionName, JoinedAt: *joinedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !visible {
		return nil, project.ErrNotFound
	}
	return members, nil
}
