// Package cook holds what the stores and the server share about cooks.
package cook

import (
	"errors"
	"time"

	"github.com/grodier/recipe-box/internal/tid"
)

type Cook struct {
	SpaceID     string
	TID         tid.TID
	AuthorID    string
	RecipeTID   tid.TID
	RecipeTitle string
	Date        time.Time
}

type Reaction struct {
	SpaceID    string
	TID        tid.TID
	AuthorID   string
	AuthorName string
	CookTID    tid.TID
	// Stars is 0 for a note without stars.
	Stars int
	Note  string
}

var (
	ErrNotFound     = errors.New("cook not found")
	ErrDuplicateTID = errors.New("duplicate cook TID")

	ErrNotYourCook     = errors.New("the cook is someone else's")
	ErrNotYourReaction = errors.New("the reaction is someone else's, or on another cook")
)
