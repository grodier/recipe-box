// Package recipe holds what the stores and the server share about recipes.
package recipe

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/grodier/recipe-box/internal/tid"
)

type Recipe struct {
	SpaceID    string
	TID        tid.TID
	AuthorID   string
	AuthorName string
	Title      string
	// Link, Image and Description can be "". Image is a web address.
	Link        string
	Image       string
	Description string
	Ingredients []string
	Steps       []string
	CookCount   int
	LastCooked  time.Time
	// StarTotal is a sum, not an average, so ratings of one dish in several
	// spaces can be averaged together.
	StarTotal   int
	RatingCount int
	VersionTID  tid.TID
	SavedAt     time.Time
	// ChangedByName is empty until someone edits the recipe.
	ChangedByName string
}

type Version struct {
	SpaceID     string
	TID         tid.TID
	AuthorID    string
	RecipeTID   tid.TID
	ReplacesTID tid.TID
	Title       string
	Link        string
	Image       string
	Description string
	Ingredients []string
	Steps       []string
}

var hasScheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*://`)

var (
	ErrNotFound        = errors.New("recipe not found")
	ErrDuplicateTID    = errors.New("duplicate recipe TID")
	ErrVersionReplaced = errors.New("recipe version already replaced")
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

// LinkKey returns what recipes' links are compared by: recipes whose links
// have the same key are the same dish, shown as one row on Recipes. It
// lowercases the scheme and host and drops the utm_ parameters and anything
// after #, which only track a visit. Callers never compare recipes without a
// link: those are never the same dish.
func LinkKey(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return link
	}
	u.Scheme, u.Host = strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	u.Fragment, u.RawFragment = "", ""
	// Why: the raw query, not url.Values, which would re-encode and reorder
	// the parameters that matter.
	var kept []string
	for p := range strings.SplitSeq(u.RawQuery, "&") {
		name, _, _ := strings.Cut(p, "=")
		if n, err := url.QueryUnescape(name); p == "" || err == nil && strings.HasPrefix(strings.ToLower(n), "utm_") {
			continue
		}
		kept = append(kept, p)
	}
	u.RawQuery, u.ForceQuery = strings.Join(kept, "&"), false
	return u.String()
}
