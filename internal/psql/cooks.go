package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

type CookStore struct {
	DB *sql.DB
}

func (s *CookStore) Create(ctx context.Context, c cook.Cook, newRecipe *recipe.Recipe, reaction *cook.Reaction) error {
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
		INSERT INTO cooks (space_id, tid, author_id, recipe_tid, cooked_on)
		VALUES ($1, $2, $3, $4, $5)`,
		c.SpaceID, c.TID, c.AuthorID, c.RecipeTID, c.Date)
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_cook_per_tid_in_a_space" {
		return cook.ErrDuplicateTID
	}
	if err != nil {
		return fmt.Errorf("insert cook: %w", err)
	}
	if reaction != nil {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO reactions (space_id, tid, author_id, cook_tid, stars, note)
			VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, ''))`,
			reaction.SpaceID, reaction.TID, reaction.AuthorID, reaction.CookTID, reaction.Stars, reaction.Note)
		if err != nil {
			return fmt.Errorf("insert reaction: %w", err)
		}
	}
	return tx.Commit()
}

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

func (s *CookStore) ListForRecipe(ctx context.Context, spaceID string, recipeTID tid.TID) ([]cook.Cook, error) {
	return s.list(ctx, `c.space_id = $1 AND c.recipe_tid = $2`, spaceID, recipeTID)
}

func (s *CookStore) ListForDays(ctx context.Context, spaceIDs []string, first, last time.Time) ([]cook.Cook, error) {
	cooks, err := s.list(ctx, `c.space_id = ANY($1) AND c.cooked_on BETWEEN $2 AND $3`, pq.Array(spaceIDs), first, last)
	slices.Reverse(cooks)
	return cooks, err
}

func (s *CookStore) list(ctx context.Context, where string, args ...any) ([]cook.Cook, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT c.space_id, c.tid, c.author_id, c.recipe_tid, v.title, c.cooked_on
		FROM cooks c
		JOIN recipe_versions v ON v.space_id = c.space_id AND v.recipe_tid = c.recipe_tid AND `+newestVersion+`
		WHERE `+where+`
		ORDER BY c.cooked_on DESC, c.created_at DESC, c.tid DESC`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("list cooks: %w", err)
	}
	defer rows.Close()
	var cooks []cook.Cook
	for rows.Next() {
		var c cook.Cook
		if err := rows.Scan(&c.SpaceID, &c.TID, &c.AuthorID, &c.RecipeTID, &c.RecipeTitle, &c.Date); err != nil {
			return nil, fmt.Errorf("list cooks: %w", err)
		}
		cooks = append(cooks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list cooks: %w", err)
	}
	return cooks, nil
}

func (s *CookStore) SaveDate(ctx context.Context, spaceID string, id tid.TID, date time.Time) error {
	_, err := s.DB.ExecContext(ctx, `UPDATE cooks SET cooked_on = $3 WHERE space_id = $1 AND tid = $2`, spaceID, id, date)
	if err != nil {
		return fmt.Errorf("save cook date: %w", err)
	}
	return nil
}

func (s *CookStore) Delete(ctx context.Context, spaceID string, id tid.TID) error {
	_, err := s.DB.ExecContext(ctx, `
		WITH its_reactions AS (
			DELETE FROM reactions WHERE space_id = $1 AND cook_tid = $2
		)
		DELETE FROM cooks WHERE space_id = $1 AND tid = $2`,
		spaceID, id)
	if err != nil {
		return fmt.Errorf("delete cook: %w", err)
	}
	return nil
}

// SaveStars leaves the author's note alone, and 0 clears their stars.
func (s *CookStore) SaveStars(ctx context.Context, r cook.Reaction) error {
	if r.Stars == 0 {
		_, err := s.DB.ExecContext(ctx, `
			WITH emptied AS (
				DELETE FROM reactions
				WHERE space_id = $1 AND cook_tid = $2 AND author_id = $3 AND note IS NULL
			)
			UPDATE reactions SET stars = NULL
			WHERE space_id = $1 AND cook_tid = $2 AND author_id = $3 AND note IS NOT NULL`,
			r.SpaceID, r.CookTID, r.AuthorID)
		if err != nil {
			return fmt.Errorf("clear stars: %w", err)
		}
		return nil
	}
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO reactions (space_id, tid, author_id, cook_tid, stars)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT ON CONSTRAINT one_reaction_per_person_on_a_cook
		DO UPDATE SET stars = EXCLUDED.stars`,
		r.SpaceID, r.TID, r.AuthorID, r.CookTID, r.Stars)
	if err != nil {
		return fmt.Errorf("save stars: %w", err)
	}
	return nil
}

// SaveNote leaves the author's stars alone, and "" clears their note.
func (s *CookStore) SaveNote(ctx context.Context, r cook.Reaction) error {
	if r.Note == "" {
		_, err := s.DB.ExecContext(ctx, `
			WITH emptied AS (
				DELETE FROM reactions
				WHERE space_id = $1 AND cook_tid = $2 AND author_id = $3 AND stars IS NULL
			)
			UPDATE reactions SET note = NULL
			WHERE space_id = $1 AND cook_tid = $2 AND author_id = $3 AND stars IS NOT NULL`,
			r.SpaceID, r.CookTID, r.AuthorID)
		if err != nil {
			return fmt.Errorf("clear note: %w", err)
		}
		return nil
	}
	res, err := s.DB.ExecContext(ctx, `
		INSERT INTO reactions (space_id, tid, author_id, cook_tid, note)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT ON CONSTRAINT one_reaction_per_tid_in_a_space
		DO UPDATE SET note = EXCLUDED.note
		WHERE reactions.author_id = EXCLUDED.author_id AND reactions.cook_tid = EXCLUDED.cook_tid`,
		r.SpaceID, r.TID, r.AuthorID, r.CookTID, r.Note)
	// Why: a star tapped after the form opened, or a second tap on Save, can
	// get their reaction in first.
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_reaction_per_person_on_a_cook" {
		res, err = s.DB.ExecContext(ctx, `
			UPDATE reactions SET note = $4
			WHERE space_id = $1 AND cook_tid = $2 AND author_id = $3`,
			r.SpaceID, r.CookTID, r.AuthorID, r.Note)
	}
	if err != nil {
		return fmt.Errorf("save note: %w", err)
	}
	saved, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save note: %w", err)
	}
	if saved == 0 {
		return cook.ErrNotYourReaction
	}
	return nil
}

func (s *CookStore) ListReactions(ctx context.Context, cooks []cook.Cook) ([]cook.Reaction, error) {
	spaceIDs, cookTIDs := make([]string, len(cooks)), make([]tid.TID, len(cooks))
	for i, c := range cooks {
		spaceIDs[i], cookTIDs[i] = c.SpaceID, c.TID
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT r.space_id, r.tid, r.author_id, a.name, r.cook_tid, r.stars, r.note
		FROM reactions r
		JOIN accounts a ON a.id = r.author_id
		WHERE (r.space_id, r.cook_tid) IN (SELECT * FROM unnest($1::uuid[], $2::text[]))
		ORDER BY r.created_at, r.tid`,
		pq.Array(spaceIDs), pq.Array(cookTIDs))
	if err != nil {
		return nil, fmt.Errorf("list reactions: %w", err)
	}
	defer rows.Close()
	var reactions []cook.Reaction
	for rows.Next() {
		var r cook.Reaction
		var stars sql.NullInt64
		var note sql.NullString
		if err := rows.Scan(&r.SpaceID, &r.TID, &r.AuthorID, &r.AuthorName, &r.CookTID, &stars, &note); err != nil {
			return nil, fmt.Errorf("list reactions: %w", err)
		}
		r.Stars, r.Note = int(stars.Int64), note.String
		reactions = append(reactions, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list reactions: %w", err)
	}
	return reactions, nil
}
