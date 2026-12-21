package psql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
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
// Personal first, then its shared spaces by name, with its default marked.
func (s *SpaceStore) List(ctx context.Context, accountID string) ([]space.Space, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT s.id, s.kind, s.tid, s.name, COALESCE(a.default_space_id = s.id, s.kind = 'personal')
		FROM spaces s
		JOIN space_members m ON m.space_id = s.id
		JOIN accounts a ON a.id = m.account_id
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
		if err := rows.Scan(&sp.ID, &sp.Kind, &key, &name, &sp.Default); err != nil {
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

// CreateShared creates a shared space with key and name, with the account
// with accountID as its only member, and returns space.ErrDuplicateTID if a
// space already has key. It becomes the account's default when it's the
// first shared space the account is in.
func (s *SpaceStore) CreateShared(ctx context.Context, accountID string, key tid.TID, name string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var spaceID string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO spaces (kind, tid, name) VALUES ($1, $2, $3) RETURNING id`,
		space.Shared, key, name).Scan(&spaceID)
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_space_per_tid" {
		return space.ErrDuplicateTID
	}
	if err != nil {
		return fmt.Errorf("insert shared space: %w", err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO space_members (space_id, space_kind, account_id) VALUES ($1, $2, $3)`,
		spaceID, space.Shared, accountID)
	if err != nil {
		return fmt.Errorf("insert shared space member: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE accounts SET default_space_id = $2
		WHERE id = $1 AND NOT EXISTS (
			SELECT 1 FROM space_members
			WHERE account_id = $1 AND space_kind = 'shared' AND space_id <> $2)`,
		accountID, spaceID)
	if err != nil {
		return fmt.Errorf("make first shared space the default: %w", err)
	}
	return tx.Commit()
}

// SetDefault makes the space with spaceID the default space of the account
// with accountID, who must be one of its members. It returns
// space.ErrNotFound if either doesn't exist.
func (s *SpaceStore) SetDefault(ctx context.Context, accountID, spaceID string) error {
	// Why: Personal is stored as NULL, as for a new account, so NULL alone
	// means Personal. Someone else's personal space keeps its ID, so the
	// foreign key refuses it.
	res, err := s.DB.ExecContext(ctx, `
		UPDATE accounts a
		SET default_space_id = CASE WHEN s.owner_id = a.id THEN NULL ELSE s.id END
		FROM spaces s
		WHERE a.id = $1 AND s.id = $2`,
		accountID, spaceID)
	if err != nil {
		return fmt.Errorf("set default space: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("set default space: %w", err)
	} else if n == 0 {
		return space.ErrNotFound
	}
	return nil
}

// Members returns the members of the space with spaceID, in the order they
// joined.
func (s *SpaceStore) Members(ctx context.Context, spaceID string) ([]account.Account, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT a.id, a.name
		FROM space_members m JOIN accounts a ON a.id = m.account_id
		WHERE m.space_id = $1
		ORDER BY m.created_at, a.id`,
		spaceID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()
	var members []account.Account
	for rows.Next() {
		var a account.Account
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return nil, fmt.Errorf("list members: %w", err)
		}
		members = append(members, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	return members, nil
}
