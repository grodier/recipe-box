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
	Path, Name string
	Recipe     recipe.Recipe
	nav        navLink
	space      space.Space
}

func (f fromPage) pathOnDay(day time.Time, spaceKey string) string {
	address, err := url.Parse(f.Path)
	if err != nil || address.Path != "/calendar" {
		return f.Path
	}
	query := address.Query()
	query.Set("day", day.Format(time.DateOnly))
	query.Del("year")
	if query.Get("space") != spaceKey {
		query.Del("space")
	}
	return "/calendar?" + query.Encode()
}

func fromCalendar(from string, spaces []space.Space) (fromPage, bool) {
	address, rawQuery, _ := strings.Cut(from, "?")
	query, err := url.ParseQuery(rawQuery)
	if address != "/calendar" || err != nil {
		return fromPage{}, false
	}
	page := fromPage{Name: "Calendar", nav: navCalendar, space: defaultSpace(spaces)}
	for name := range query {
		value := query.Get(name)
		switch name {
		case "day":
			_, err = time.Parse(time.DateOnly, value)
		case "year":
			_, err = time.Parse("2006", value)
		case "view":
			if value != "week" {
				return fromPage{}, false
			}
		case "space":
			if value != "" {
				page.space, err = findSpace(spaces, value)
			}
		default:
			return fromPage{}, false
		}
		if err != nil {
			return fromPage{}, false
		}
		query.Set(name, value)
	}
	page.Path = strings.TrimSuffix("/calendar?"+query.Encode(), "?")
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
	if page, ok := fromCalendar(from, spaces); ok {
		return page, nil
	}
	address, rawQuery, _ := strings.Cut(from, "?")
	for _, sp := range spaces {
		switch from {
		case filteredRecipesPath(sp.Key):
			return fromPage{Path: from, Name: "Recipes", nav: navRecipes, space: sp}, nil
		case spacePath(sp.Key):
			return fromPage{Path: from, Name: sp.Name, nav: navSettings, space: sp}, nil
		}
		id, err := tid.Parse(path.Base(address))
		if err != nil {
			continue
		}
		switch address {
		case recipePath(sp.Key, id):
			rec, err := s.recipes.Get(ctx, sp.ID, id)
			if errors.Is(err, recipe.ErrNotFound) {
				return recipes, nil
			}
			return fromPage{Path: address, Name: rec.Title, Recipe: rec, nav: navRecipes, space: sp}, err
		case cookPath(sp.Key, id):
			_, err := s.cooks.Get(ctx, sp.ID, id)
			if errors.Is(err, cook.ErrNotFound) {
				return recipes, nil
			}
			page := fromPage{Path: address, Name: "Cook", nav: navRecipes, space: sp}
			query, _ := url.ParseQuery(rawQuery)
			if calendar, ok := fromCalendar(query.Get("from"), []space.Space{sp}); ok {
				page.Path, page.nav = cookPathFrom(sp.Key, id, calendar.Path), navCalendar
			}
			return page, err
		}
	}
	return recipes, nil
}
