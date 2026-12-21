package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type CookStore struct {
	DB *sql.DB
}

// Create saves c, reading only the IDs of CookedBy. If newRecipe isn't nil it
// saves that too, and either both are saved or neither is. It returns
// cook.ErrDuplicateTID if the space already has a cook with c's TID or a
// recipe with newRecipe's.
func (s *CookStore) Create(ctx context.Context, c cook.Cook, newRecipe *recipe.Recipe) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if newRecipe != nil {
		if err := insertRecipe(ctx, tx, *newRecipe); err != nil {
			if errors.Is(err, recipe.ErrDuplicateTID) {
				return cook.ErrDuplicateTID
			}
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO cooks (space_id, tid, author_id, recipe_tid, cooked_on, changes)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))`,
		c.SpaceID, c.TID, c.AuthorID, c.RecipeTID, c.Date, c.Changes)
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_cook_per_tid_in_a_space" {
		return cook.ErrDuplicateTID
	}
	if err != nil {
		return fmt.Errorf("insert cook: %w", err)
	}
	for _, a := range c.CookedBy {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO cooked_by (space_id, cook_tid, account_id) VALUES ($1, $2, $3)`, c.SpaceID, c.TID, a.ID)
		if err != nil {
			return fmt.Errorf("insert who cooked: %w", err)
		}
	}
	return tx.Commit()
}

// Get returns the cook with id in the space with spaceID, or cook.ErrNotFound.
func (s *CookStore) Get(ctx context.Context, spaceID string, id tid.TID) (cook.Cook, error) {
	cooks, err := s.list(ctx, `c.space_id = $1 AND c.tid = $2`, spaceID, id)
	if err != nil {
		return cook.Cook{}, err
	}
	if len(cooks) == 0 {
		return cook.Cook{}, cook.ErrNotFound
	}
	return cooks[0], nil
}

// ListForRecipe returns the cooks of the recipe with recipeTID in the space
// with spaceID, last cooked first.
func (s *CookStore) ListForRecipe(ctx context.Context, spaceID string, recipeTID tid.TID) ([]cook.Cook, error) {
	return s.list(ctx, `c.space_id = $1 AND c.recipe_tid = $2`, spaceID, recipeTID)
}

func (s *CookStore) list(ctx context.Context, where string, args ...any) ([]cook.Cook, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT c.space_id, c.tid, c.author_id, c.recipe_tid, c.cooked_on, c.changes,
			array_agg(a.id ORDER BY m.created_at, a.id), array_agg(a.name ORDER BY m.created_at, a.id)
		FROM cooks c
		JOIN cooked_by b ON b.space_id = c.space_id AND b.cook_tid = c.tid
		JOIN space_members m ON m.space_id = b.space_id AND m.account_id = b.account_id
		JOIN accounts a ON a.id = b.account_id
		WHERE `+where+`
		GROUP BY c.space_id, c.tid
		ORDER BY c.cooked_on DESC, c.created_at DESC, c.tid DESC`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("list cooks: %w", err)
	}
	defer rows.Close()
	var cooks []cook.Cook
	for rows.Next() {
		var c cook.Cook
		var changes sql.NullString
		var ids, names []string
		if err := rows.Scan(&c.SpaceID, &c.TID, &c.AuthorID, &c.RecipeTID, &c.Date, &changes, pq.Array(&ids), pq.Array(&names)); err != nil {
			return nil, fmt.Errorf("list cooks: %w", err)
		}
		c.Changes = changes.String
		for i, id := range ids {
			c.CookedBy = append(c.CookedBy, account.Account{ID: id, Name: names[i]})
		}
		cooks = append(cooks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list cooks: %w", err)
	}
	return cooks, nil
}
