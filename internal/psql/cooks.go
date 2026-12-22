package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type CookStore struct {
	DB *sql.DB
}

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
	return tx.Commit()
}

func (s *CookStore) Get(ctx context.Context, spaceID string, id tid.TID) (cook.Cook, error) {
	cooks, err := s.list(ctx, `space_id = $1 AND tid = $2`, spaceID, id)
	if err != nil {
		return cook.Cook{}, err
	}
	if len(cooks) == 0 {
		return cook.Cook{}, cook.ErrNotFound
	}
	return cooks[0], nil
}

func (s *CookStore) ListForRecipe(ctx context.Context, spaceID string, recipeTID tid.TID) ([]cook.Cook, error) {
	return s.list(ctx, `space_id = $1 AND recipe_tid = $2`, spaceID, recipeTID)
}

func (s *CookStore) list(ctx context.Context, where string, args ...any) ([]cook.Cook, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT space_id, tid, author_id, recipe_tid, cooked_on, changes
		FROM cooks
		WHERE `+where+`
		ORDER BY cooked_on DESC, created_at DESC, tid DESC`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("list cooks: %w", err)
	}
	defer rows.Close()
	var cooks []cook.Cook
	for rows.Next() {
		var c cook.Cook
		var changes sql.NullString
		if err := rows.Scan(&c.SpaceID, &c.TID, &c.AuthorID, &c.RecipeTID, &c.Date, &changes); err != nil {
			return nil, fmt.Errorf("list cooks: %w", err)
		}
		c.Changes = changes.String
		cooks = append(cooks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list cooks: %w", err)
	}
	return cooks, nil
}
