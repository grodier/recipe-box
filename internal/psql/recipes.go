package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type RecipeStore struct {
	DB *sql.DB
}

// Create saves r with its SpaceID, TID, AuthorID, Title and Link, and returns
// recipe.ErrDuplicateTID if the space already has a recipe with that TID.
func (s *RecipeStore) Create(ctx context.Context, r recipe.Recipe) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO recipes (space_id, tid, author_id, title, link) VALUES ($1, $2, $3, $4, NULLIF($5, ''))`,
		r.SpaceID, r.TID, r.AuthorID, r.Title, r.Link)
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_recipe_per_tid_in_a_space" {
		return recipe.ErrDuplicateTID
	}
	if err != nil {
		return fmt.Errorf("insert recipe: %w", err)
	}
	return nil
}

// Get returns the recipe with id in the space with spaceID, with its author's
// name, or recipe.ErrNotFound.
func (s *RecipeStore) Get(ctx context.Context, spaceID string, id tid.TID) (recipe.Recipe, error) {
	r := recipe.Recipe{SpaceID: spaceID, TID: id}
	var link sql.NullString
	err := s.DB.QueryRowContext(ctx, `
		SELECT r.author_id, a.name, r.title, r.link, r.created_at
		FROM recipes r JOIN accounts a ON a.id = r.author_id
		WHERE r.space_id = $1 AND r.tid = $2`,
		spaceID, id).Scan(&r.AuthorID, &r.AuthorName, &r.Title, &link, &r.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	if err != nil {
		return recipe.Recipe{}, err
	}
	r.Link = link.String
	return r, nil
}
