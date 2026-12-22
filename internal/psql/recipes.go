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
	return insertRecipe(ctx, s.DB, r)
}

func insertRecipe(ctx context.Context, db execer, r recipe.Recipe) error {
	_, err := db.ExecContext(ctx,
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
	var lastCooked sql.NullTime
	err := s.DB.QueryRowContext(ctx, `
		SELECT r.author_id, a.name, r.title, r.link, r.created_at, count(c.tid), max(c.cooked_on)
		FROM recipes r
		JOIN accounts a ON a.id = r.author_id
		LEFT JOIN cooks c ON c.space_id = r.space_id AND c.recipe_tid = r.tid
		WHERE r.space_id = $1 AND r.tid = $2
		GROUP BY r.space_id, r.tid, a.id`,
		spaceID, id).Scan(&r.AuthorID, &r.AuthorName, &r.Title, &link, &r.CreatedAt, &r.CookCount, &lastCooked)
	if errors.Is(err, sql.ErrNoRows) {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	if err != nil {
		return recipe.Recipe{}, err
	}
	r.Link, r.LastCooked = link.String, lastCooked.Time
	return r, nil
}

// List returns the recipes in the spaces with spaceIDs, newest saved first,
// without their authors' names.
func (s *RecipeStore) List(ctx context.Context, spaceIDs []string) ([]recipe.Recipe, error) {
	// Why: the client makes the TID, so a phone with a wrong clock would pin
	// its recipe to the top; the server sets created_at. The TID only breaks a
	// tie.
	rows, err := s.DB.QueryContext(ctx, `
		SELECT r.space_id, r.tid, r.author_id, r.title, r.link, r.created_at, count(c.tid), max(c.cooked_on)
		FROM recipes r LEFT JOIN cooks c ON c.space_id = r.space_id AND c.recipe_tid = r.tid
		WHERE r.space_id = ANY($1)
		GROUP BY r.space_id, r.tid
		ORDER BY r.created_at DESC, r.tid DESC, r.space_id`,
		pq.Array(spaceIDs))
	if err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}
	defer rows.Close()
	var recipes []recipe.Recipe
	for rows.Next() {
		var r recipe.Recipe
		var link sql.NullString
		var lastCooked sql.NullTime
		if err := rows.Scan(&r.SpaceID, &r.TID, &r.AuthorID, &r.Title, &link, &r.CreatedAt, &r.CookCount, &lastCooked); err != nil {
			return nil, fmt.Errorf("list recipes: %w", err)
		}
		r.Link, r.LastCooked = link.String, lastCooked.Time
		recipes = append(recipes, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}
	return recipes, nil
}
