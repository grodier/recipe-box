package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/grodier/recipe-box/internal/account"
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

// Personal returns the personal space of the account with accountID, named
// "Personal" and with its members, or space.ErrNotFound.
func (s *SpaceStore) Personal(ctx context.Context, accountID string) (space.Space, error) {
	sp := space.Space{Kind: space.Personal, Name: space.PersonalName}
	err := s.DB.QueryRowContext(ctx,
		`SELECT id FROM spaces WHERE kind = $1 AND owner_id = $2`,
		space.Personal, accountID).Scan(&sp.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return space.Space{}, space.ErrNotFound
	}
	if err != nil {
		return space.Space{}, err
	}

	rows, err := s.DB.QueryContext(ctx, `
		SELECT a.id, a.name
		FROM space_members m JOIN accounts a ON a.id = m.account_id
		WHERE m.space_id = $1
		ORDER BY m.created_at, a.name`, sp.ID)
	if err != nil {
		return space.Space{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var a account.Account
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return space.Space{}, err
		}
		sp.Members = append(sp.Members, a)
	}
	return sp, rows.Err()
}
