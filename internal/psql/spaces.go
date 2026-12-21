package psql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/grodier/recipe-box/internal/space"
)

type SpaceStore struct {
	DB *sql.DB
}

func createPersonalSpace(ctx context.Context, tx *sql.Tx, accountID string) error {
	var spaceID string
	err := tx.QueryRowContext(ctx,
		`INSERT INTO spaces (kind, owner_id) VALUES ($1, $2) RETURNING id`,
		space.Personal, accountID).Scan(&spaceID)
	if err != nil {
		return fmt.Errorf("insert personal space: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO space_members (space_id, space_kind, account_id) VALUES ($1, $2, $3)`,
		spaceID, space.Personal, accountID)
	if err != nil {
		return fmt.Errorf("insert personal space member: %w", err)
	}
	return nil
}

// List returns the spaces the account with accountID is a member of:
// Personal first, then its shared spaces by name.
func (s *SpaceStore) List(ctx context.Context, accountID string) ([]space.Space, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT s.id, s.kind, s.tid, s.name
		FROM spaces s JOIN space_members m ON m.space_id = s.id
		WHERE m.account_id = $1
		ORDER BY s.kind = 'shared', lower(s.name), s.name, s.tid`,
		accountID)
	if err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	defer rows.Close()
	var spaces []space.Space
	for rows.Next() {
		var sp space.Space
		var key, name sql.NullString
		if err := rows.Scan(&sp.ID, &sp.Kind, &key, &name); err != nil {
			return nil, fmt.Errorf("list spaces: %w", err)
		}
		sp.Key, sp.Name = key.String, name.String
		if sp.Kind == space.Personal {
			sp.Key, sp.Name = space.PersonalKey, space.PersonalName
		}
		spaces = append(spaces, sp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	return spaces, nil
}
