// Package recipe holds what the stores and the server share about recipes: a
// title and an optional link to where the dish came from, in one space.
package recipe

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/grodier/recipe-box/internal/tid"
)

// A Recipe is identified by its space and TID. It holds a link, never a copy
// of the recipe.
type Recipe struct {
	SpaceID    string
	TID        tid.TID
	AuthorID   string
	AuthorName string
	Title      string
	// Link is "" for a recipe without one.
	Link      string
	CreatedAt time.Time
}

var hasScheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://`)

var (
	ErrNotFound = errors.New("recipe not found")
	// ErrDuplicateTID means the space already has a recipe with that TID.
	ErrDuplicateTID = errors.New("duplicate recipe TID")
)

// ParseLink returns the link to store for what someone typed, or false if it
// isn't a web address. A link with no scheme gets https://; any scheme but
// http or https is refused. Callers trim it first.
func ParseLink(s string) (string, bool) {
	if !hasScheme.MatchString(s) {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", false
	}
	// Why: a host with no dot, like "https://chicken", is almost always a
	// title typed into the link field.
	if host := u.Hostname(); !strings.Contains(strings.Trim(host, "."), ".") {
		return "", false
	}
	return s, true
}
