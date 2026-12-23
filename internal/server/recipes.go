package server

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type recipesPage struct {
	appPage
	Spaces  []space.Space
	Recipes []recipeRow
}

func defaultSpace(spaces []space.Space) space.Space {
	for _, sp := range spaces {
		if sp.Default {
			return sp
		}
	}
	return space.Space{}
}

func (p recipesPage) OnlyYouCanSee() bool {
	if p.Space.Key != "" {
		return p.Space.Kind == space.Personal
	}
	return len(p.Spaces) == 1 && p.Spaces[0].Kind == space.Personal
}

type recipeRow struct {
	Path, Title, Site, SpaceNames string
	CookCountText, LastCookedText string
}

func (s *Server) recipesHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageAt(navRecipes))
	spaces, err := s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	shown := spaces
	if q := r.URL.Query(); q.Has("space") {
		page.Space, err = findSpace(spaces, q.Get("space"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		shown = []space.Space{page.Space}
	}
	ids := make([]string, len(shown))
	for i, sp := range shown {
		ids[i] = sp.ID
	}
	recipes, err := s.recipes.List(r.Context(), ids)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "recipes.html", recipesPage{
		appPage: page,
		Spaces:  spaces,
		Recipes: recipeRows(recipes, shown, s.now().UTC()),
	})
}

func recipeRows(recipes []recipe.Recipe, spaces []space.Space, now time.Time) []recipeRow {
	place := make(map[string]int, len(spaces))
	for i, sp := range spaces {
		place[sp.ID] = i
	}
	var dishes [][]recipe.Recipe
	byLink := map[string][]int{}
	placed := map[[2]string]int{}
	for _, rec := range recipes {
		if rec.Link == "" {
			dishes = append(dishes, []recipe.Recipe{rec})
			continue
		}
		key := recipe.LinkKey(rec.Link)
		// Why: a row opens one recipe per space, so a space's nth copy of a
		// link goes in the link's nth row, starting it if there's none yet.
		// Otherwise Recipes could not open a second copy in one space.
		inSpace := [2]string{key, rec.SpaceID}
		n := placed[inSpace]
		placed[inSpace]++
		if n < len(byLink[key]) {
			d := byLink[key][n]
			dishes[d] = append(dishes[d], rec)
			continue
		}
		byLink[key] = append(byLink[key], len(dishes))
		dishes = append(dishes, []recipe.Recipe{rec})
	}

	rows := make([]recipeRow, len(dishes))
	for i, dish := range dishes {
		slices.SortFunc(dish, func(a, b recipe.Recipe) int { return place[a.SpaceID] - place[b.SpaceID] })
		open := dish[0]
		names := make([]string, len(dish))
		cookCount, lastCooked := 0, time.Time{}
		for j, rec := range dish {
			sp := spaces[place[rec.SpaceID]]
			names[j] = sp.Name
			cookCount += rec.CookCount
			if rec.LastCooked.After(lastCooked) {
				lastCooked = rec.LastCooked
			}
			if sp.Default {
				open = rec
			}
		}
		rows[i] = recipeRow{Path: recipePath(spaces[place[open.SpaceID]].Key, open.TID), Title: open.Title, Site: site(open.Link)}
		rows[i].CookCountText, rows[i].LastCookedText = cookedText(cookCount, shownDate(lastCooked, now))
		if len(spaces) > 1 {
			rows[i].SpaceNames = strings.Join(names, " · ")
		}
	}
	return rows
}

func cookedText(count int, lastCooked string) (countText, lastText string) {
	switch count {
	case 0:
		return "not cooked yet", ""
	case 1:
		return "cooked once", lastCooked
	case 2:
		return "cooked twice", "last " + lastCooked
	}
	return fmt.Sprintf("cooked %d times", count), "last " + lastCooked
}

type recipeForm struct {
	TID         tid.TID
	Title, Link string
	validator.Validator
}

type addRecipePage struct {
	appPage
	Spaces []space.Space
	From   fromPage
	Form   recipeForm
}

func (s *Server) addRecipeHandler(w http.ResponseWriter, r *http.Request) {
	page := addRecipePage{appPage: s.newAppPage(r, formUnder(navRecipes))}
	var err error
	page.Spaces, err = s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.From, err = s.findFromPage(r.Context(), r.URL.Query().Get("from"), page.Spaces)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Space = page.From.space
	page.Form = recipeForm{TID: tid.New()}
	s.render(w, r, http.StatusOK, "add_recipe.html", page)
}

func (s *Server) addRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	page := addRecipePage{appPage: s.newAppPage(r, formUnder(navRecipes))}
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page.Spaces, err = s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Space, err = findSpace(page.Spaces, r.PostForm.Get("space"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page.From, err = s.findFromPage(r.Context(), r.PostForm.Get("from"), page.Spaces)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	form := recipeForm{
		TID:   id,
		Title: strings.TrimSpace(r.PostForm.Get("title")),
		Link:  strings.TrimSpace(r.PostForm.Get("link")),
	}
	link := checkRecipe(&form.Validator, form.Title, form.Link)
	if !form.Valid() {
		page.Form = form
		s.render(w, r, http.StatusUnprocessableEntity, "add_recipe.html", page)
		return
	}

	err = s.recipes.Create(r.Context(), recipe.Recipe{
		SpaceID: page.Space.ID, TID: id, AuthorID: page.Account.ID, Title: form.Title, Link: link,
	})
	if errors.Is(err, recipe.ErrDuplicateTID) {
		saved, err := s.recipes.Get(r.Context(), page.Space.ID, id)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		// Why: the same person saving the same form again, after a double
		// tap or a retry, gets the recipe they already saved.
		if saved.AuthorID == page.Account.ID {
			http.Redirect(w, r, recipePath(page.Space.Key, id), http.StatusSeeOther)
			return
		}
		form.TID = tid.New()
		form.AddNonFieldError("That didn't save. Please save again.")
		page.Form = form
		s.render(w, r, http.StatusConflict, "add_recipe.html", page)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, recipePath(page.Space.Key, id), http.StatusSeeOther)
}

func checkRecipe(v *validator.Validator, title, typedLink string) (link string) {
	v.CheckField(validator.NotBlank(title), "title", "Give the recipe a title.")
	v.CheckField(validator.MaxChars(title, 200), "title", "Make the title 200 characters or fewer.")
	if typedLink == "" {
		return ""
	}
	link, ok := recipe.ParseLink(typedLink)
	v.CheckField(ok, "link", "That isn't a web address. Paste the link to the recipe.")
	v.CheckField(validator.MaxChars(typedLink, 2000), "link", "That link is too long. Paste a link of 2,000 characters or fewer.")
	return link
}

type fromPage struct {
	Path, Name  string
	Recipe      recipe.Recipe
	SelectedDay time.Time
	nav         navLink
	space       space.Space
	calendar    url.Values
}

func (f fromPage) pathAfterSaving(cooked time.Time, spaceKey string) string {
	if f.calendar == nil {
		return f.Path
	}
	query := maps.Clone(f.calendar)
	query.Set("day", cooked.Format(time.DateOnly))
	if query.Get("space") != spaceKey {
		query.Del("space")
	}
	return "/calendar?" + query.Encode()
}

func calendarFromPage(rawQuery string, spaces []space.Space) (fromPage, bool) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return fromPage{}, false
	}
	page := fromPage{Name: "Calendar", nav: navCalendar, space: defaultSpace(spaces), calendar: url.Values{}}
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
		page.calendar.Set(name, value)
	}
	page.Path = strings.TrimSuffix("/calendar?"+page.calendar.Encode(), "?")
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
		if page, ok := calendarFromPage(query, spaces); ok {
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

type recipePage struct {
	appPage
	Recipe                        recipe.Recipe
	Site                          string
	AddedDate                     string
	AverageStars                  string
	RatingCount                   int
	CookCountText, LastCookedText string
	Cooks                         []cookRow
}

type cookRow struct {
	Path, Date string
	Reactions  cookReactions
}

func (c cookRow) FirstNotes() []cook.Reaction {
	c.Reactions.Yours.AuthorName = "You"
	notes := c.Reactions.Notes()
	return notes[:min(len(notes), 2)]
}

func (s *Server) recipeHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageUnder(navRecipes))
	id, err := tid.Parse(chi.URLParam(r, "tid"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	rec, err := s.recipes.Get(r.Context(), page.Space.ID, id)
	if errors.Is(err, recipe.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	cooks, err := s.cooks.ListForRecipe(r.Context(), page.Space.ID, id)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	cookTIDs := make([]tid.TID, len(cooks))
	for i, c := range cooks {
		cookTIDs[i] = c.TID
	}
	reactions, err := s.cooks.ListReactions(r.Context(), page.Space.ID, cookTIDs)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	byCook := map[tid.TID][]cook.Reaction{}
	for _, reaction := range reactions {
		byCook[reaction.CookTID] = append(byCook[reaction.CookTID], reaction)
	}
	now := s.now().UTC()
	rows := make([]cookRow, len(cooks))
	for i, c := range cooks {
		rows[i] = cookRow{
			Path:      cookPath(page.Space.Key, c.TID),
			Date:      shownDate(c.Date, now),
			Reactions: newCookReactions(byCook[c.TID], page.Account.ID),
		}
	}
	average, ratingCount := averageStars(reactions)
	countText, lastText := cookedText(rec.CookCount, shownDate(rec.LastCooked, now))
	s.render(w, r, http.StatusOK, "recipe.html", recipePage{
		appPage:        page,
		Recipe:         rec,
		Site:           site(rec.Link),
		AddedDate:      shownDate(rec.CreatedAt.UTC(), now),
		AverageStars:   average,
		RatingCount:    ratingCount,
		CookCountText:  countText,
		LastCookedText: lastText,
		Cooks:          rows,
	})
}

func site(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func shownDate(t, now time.Time) string {
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}
