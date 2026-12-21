// Package cook holds what the stores and the server share about cooks: one
// time a space made one of its recipes.
package cook

import (
	"errors"
	"time"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/tid"
)

// A Cook is identified by its space and TID.
type Cook struct {
	SpaceID  string
	TID      tid.TID
	AuthorID string
	// RecipeTID names a recipe in the same space.
	RecipeTID tid.TID
	// Date is the day it was cooked, as midnight UTC. It has no time of day.
	Date time.Time
	// CookedBy is one or more members of the space, in the order they joined it.
	CookedBy []account.Account
	// Changes is what they did differently from the recipe, or "".
	Changes string
}

var (
	ErrNotFound     = errors.New("cook not found")
	ErrDuplicateTID = errors.New("duplicate cook TID")
)
