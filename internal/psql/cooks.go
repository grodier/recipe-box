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
		INSERT INTO cooks (space_id, tid, author_id, recipe_tid, cooked_on, changes)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))`,
		c.SpaceID, c.TID, c.AuthorID, c.RecipeTID, c.Date, c.Changes)
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_cook_per_tid_in_a_space" {
		return cook.ErrDuplicateTID
	}
	if err != nil {
		return fmt.Errorf("insert cook: %w", err)
	}
	if reaction != nil {
		if err := saveReaction(ctx, tx, *reaction); err != nil {
			return err
		}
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

func (s *CookStore) SaveReaction(ctx context.Context, r cook.Reaction) error {
	return saveReaction(ctx, s.DB, r)
}

func saveReaction(ctx context.Context, db execer, r cook.Reaction) error {
	res, err := db.ExecContext(ctx, `
		INSERT INTO reactions (space_id, tid, author_id, cook_tid, stars, note)
		VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, ''))
		ON CONFLICT ON CONSTRAINT one_reaction_per_tid_in_a_space
		DO UPDATE SET stars = EXCLUDED.stars, note = EXCLUDED.note
		WHERE reactions.author_id = EXCLUDED.author_id AND reactions.cook_tid = EXCLUDED.cook_tid`,
		r.SpaceID, r.TID, r.AuthorID, r.CookTID, r.Stars, r.Note)
	if e := pq.As(err, pqerror.UniqueViolation); e != nil && e.Constraint == "one_reaction_per_person_on_a_cook" {
		return cook.ErrAlreadyReacted
	}
	if err != nil {
		return fmt.Errorf("save reaction: %w", err)
	}
	saved, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("save reaction: %w", err)
	}
	if saved == 0 {
		return cook.ErrNotYourReaction
	}
	return nil
}

func (s *CookStore) ListReactions(ctx context.Context, spaceID string, cookTID tid.TID) ([]cook.Reaction, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT r.space_id, r.tid, r.author_id, a.name, r.cook_tid, r.stars, r.note
		FROM reactions r
		JOIN accounts a ON a.id = r.author_id
		WHERE r.space_id = $1 AND r.cook_tid = $2
		ORDER BY r.created_at, r.tid`,
		spaceID, cookTID)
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
