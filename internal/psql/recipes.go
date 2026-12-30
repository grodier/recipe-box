package psql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type RecipeStore struct {
	DB *sql.DB
}

func (s *RecipeStore) Create(ctx context.Context, r recipe.Recipe) error {
	return insertRecipe(ctx, s.DB, r)
}

func insertRecipe(ctx context.Context, db execer, r recipe.Recipe) error {
	_, err := db.ExecContext(ctx,
		`WITH the_recipe AS (
			INSERT INTO recipes (space_id, tid, author_id) VALUES ($1, $2, $3)
		)
		INSERT INTO recipe_versions (space_id, tid, author_id, recipe_tid, title, link, image, description, ingredients, steps)
		VALUES ($1, $2, $3, $2, $4, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), $8, $9)`,
		r.SpaceID, r.TID, r.AuthorID, r.Title, r.Link, r.Image, r.Description,
		pq.Array(r.Ingredients), pq.Array(r.Steps))
	if e := pq.As(err, pqerror.UniqueViolation); e != nil &&
		(e.Constraint == "one_recipe_per_tid_in_a_space" || e.Constraint == "one_version_per_tid_in_a_space") {
		return recipe.ErrDuplicateTID
	}
	if err != nil {
		return fmt.Errorf("insert recipe: %w", err)
	}
	return nil
}

func (s *RecipeStore) SaveVersion(ctx context.Context, v recipe.Version) error {
	_, err := s.DB.ExecContext(ctx,
		`INSERT INTO recipe_versions (space_id, tid, author_id, recipe_tid, replaces_tid, title, link, image, description, ingredients, steps)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), $10, $11)`,
		v.SpaceID, v.TID, v.AuthorID, v.RecipeTID, v.ReplacesTID, v.Title, v.Link, v.Image, v.Description,
		pq.Array(v.Ingredients), pq.Array(v.Steps))
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_version_replaces_each" {
		return recipe.ErrVersionReplaced
	}
	if err != nil {
		return fmt.Errorf("save recipe version: %w", err)
	}
	return nil
}

// Why: never by TID or created_at, because clocks can be wrong.
const newestVersion = `NOT EXISTS (
	SELECT 1 FROM recipe_versions newer
	WHERE newer.space_id = v.space_id AND newer.recipe_tid = v.recipe_tid AND newer.replaces_tid = v.tid)`

// Get returns the recipe with id in the space with spaceID, or
// recipe.ErrNotFound.
func (s *RecipeStore) Get(ctx context.Context, spaceID string, id tid.TID) (recipe.Recipe, error) {
	return s.get(ctx, newestVersion, spaceID, id)
}

func (s *RecipeStore) GetFirstVersion(ctx context.Context, spaceID string, id tid.TID) (recipe.Recipe, error) {
	return s.get(ctx, `v.replaces_tid IS NULL`, spaceID, id)
}

func (s *RecipeStore) GetVersion(ctx context.Context, spaceID string, id, versionTID tid.TID) (recipe.Recipe, error) {
	return s.get(ctx, `v.tid = $3`, spaceID, id, versionTID)
}

func (s *RecipeStore) get(ctx context.Context, versionWhere string, args ...any) (recipe.Recipe, error) {
	recipes, err := s.list(ctx, versionWhere, `r.space_id = $1 AND r.tid = $2`, args...)
	if err != nil {
		return recipe.Recipe{}, err
	}
	if len(recipes) == 0 {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	return recipes[0], nil
}

// List returns the recipes in the spaces with spaceIDs, newest added first.
func (s *RecipeStore) List(ctx context.Context, spaceIDs []string) ([]recipe.Recipe, error) {
	return s.list(ctx, newestVersion, `r.space_id = ANY($1)`, pq.Array(spaceIDs))
}

func (s *RecipeStore) list(ctx context.Context, versionWhere, where string, args ...any) ([]recipe.Recipe, error) {
	// Why: the client makes the TID, so a phone with a wrong clock would pin
	// its recipe to the top; the server sets created_at. The TID only breaks a
	// tie.
	rows, err := s.DB.QueryContext(ctx, `
		SELECT r.space_id, r.tid, r.author_id, a.name, v.title, v.link, v.image, v.description, v.ingredients, v.steps,
			count(DISTINCT c.tid), max(c.cooked_on), COALESCE(sum(re.stars), 0), count(re.stars),
			v.tid, v.created_at, changer.name
		FROM recipes r
		JOIN recipe_versions v ON v.space_id = r.space_id AND v.recipe_tid = r.tid AND `+versionWhere+`
		JOIN accounts a ON a.id = r.author_id
		LEFT JOIN accounts changer ON changer.id = v.author_id AND v.replaces_tid IS NOT NULL
		LEFT JOIN cooks c ON c.space_id = r.space_id AND c.recipe_tid = r.tid
		LEFT JOIN reactions re ON re.space_id = c.space_id AND re.cook_tid = c.tid
		WHERE `+where+`
		GROUP BY r.space_id, r.tid, v.space_id, v.tid, a.id, changer.id
		ORDER BY r.created_at DESC, r.tid DESC, r.space_id`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}
	defer rows.Close()
	var recipes []recipe.Recipe
	for rows.Next() {
		var r recipe.Recipe
		var link, image, description, changedByName sql.NullString
		var lastCooked sql.NullTime
		if err := rows.Scan(&r.SpaceID, &r.TID, &r.AuthorID, &r.AuthorName, &r.Title, &link, &image, &description,
			pq.Array(&r.Ingredients), pq.Array(&r.Steps), &r.CookCount, &lastCooked, &r.StarTotal, &r.RatingCount,
			&r.VersionTID, &r.SavedAt, &changedByName); err != nil {
			return nil, fmt.Errorf("list recipes: %w", err)
		}
		r.Link, r.Image, r.Description = link.String, image.String, description.String
		r.LastCooked, r.ChangedByName = lastCooked.Time, changedByName.String
		recipes = append(recipes, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}
	return recipes, nil
}
