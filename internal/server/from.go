package server

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
)

type fromPage struct {
	Path, Name  string
	Recipe      recipe.Recipe
	SelectedDay time.Time
	nav         navLink
	space       space.Space
}

func (f fromPage) pathAfterSaving(cooked time.Time, spaceKey string) string {
	address, err := url.Parse(f.Path)
	if err != nil || address.Path != "/calendar" {
		return f.Path
	}
	query := address.Query()
	query.Set("day", cooked.Format(time.DateOnly))
	if query.Get("space") != spaceKey {
		query.Del("space")
	}
	return "/calendar?" + query.Encode()
}

func fromCalendar(rawQuery string, spaces []space.Space) (fromPage, bool) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return fromPage{}, false
	}
	page := fromPage{Name: "Calendar", nav: navCalendar, space: defaultSpace(spaces)}
	checked := url.Values{}
	for name := range query {
		value := query.Get(name)
		switch name {
		case "day":
			page.SelectedDay, err = time.Parse(time.DateOnly, value)
		case "view":
			if value != "week" {
				return fromPage{}, false
			}
		case "space":
			page.space, err = findSpace(spaces, value)
		default:
			return fromPage{}, false
		}
		if err != nil {
			return fromPage{}, false
		}
		checked.Set(name, value)
	}
	page.Path = strings.TrimSuffix("/calendar?"+checked.Encode(), "?")
	return page, true
}

// Why: from comes from the address, so it could send the back link, Cancel
// and Save off the site.
func (s *Server) findFromPage(ctx context.Context, from string, spaces []space.Space) (fromPage, error) {
	start := defaultSpace(spaces)
	recipes := fromPage{Path: "/recipes", Name: "Recipes", nav: navRecipes, space: start}
	switch from {
	case "/discover":
		return fromPage{Path: from, Name: "Discover", nav: navDiscover, space: start}, nil
	case "/settings":
		return fromPage{Path: from, Name: "Settings", nav: navSettings, space: start}, nil
	}
	if address, query, _ := strings.Cut(from, "?"); address == "/calendar" {
		if page, ok := fromCalendar(query, spaces); ok {
			return page, nil
		}
		return recipes, nil
	}
	for _, sp := range spaces {
		switch from {
		case filteredRecipesPath(sp.Key):
			return fromPage{Path: from, Name: "Recipes", nav: navRecipes, space: sp}, nil
		case spacePath(sp.Key):
			return fromPage{Path: from, Name: sp.Name, nav: navSettings, space: sp}, nil
		}
		id, err := tid.Parse(path.Base(from))
		if err != nil {
			continue
		}
		switch from {
		case recipePath(sp.Key, id):
			rec, err := s.recipes.Get(ctx, sp.ID, id)
			if errors.Is(err, recipe.ErrNotFound) {
				return recipes, nil
			}
			return fromPage{Path: from, Name: rec.Title, Recipe: rec, nav: navRecipes, space: sp}, err
		case cookPath(sp.Key, id):
			_, err := s.cooks.Get(ctx, sp.ID, id)
			if errors.Is(err, cook.ErrNotFound) {
				return recipes, nil
			}
			return fromPage{Path: from, Name: "Cook", nav: navRecipes, space: sp}, err
		}
	}
	return recipes, nil
}
