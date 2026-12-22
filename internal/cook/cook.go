// Package cook holds what the stores and the server share about cooks.
package cook

import (
	"errors"
	"time"

	"github.com/grodier/recipe-box/internal/tid"
)

type Cook struct {
	SpaceID   string
	TID       tid.TID
	AuthorID  string
	RecipeTID tid.TID
	Date      time.Time
	Changes   string
}

var (
	ErrNotFound     = errors.New("cook not found")
	ErrDuplicateTID = errors.New("duplicate cook TID")
)
