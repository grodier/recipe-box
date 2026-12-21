package server

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type recipesPage struct {
	appPage
	Recipes       []recipeRow
	Filter        []spaceChoice
	AddTo         space.Space
	OnlyYouCanSee bool
}

type recipeRow struct {
	Path, Title, Site, SpaceNames string
}

type spaceChoice struct {
	Name, Path string
	Current    bool
}

func (s *Server) recipesHandler(w http.ResponseWriter, r *http.Request) {
	page := newAppPage(r, pageAt(navRecipes))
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

	data := recipesPage{
		appPage:       page,
		Recipes:       recipeRows(recipes, spaces, defaultSpaceKey(r)),
		AddTo:         page.Space,
		OnlyYouCanSee: len(shown) == 1 && shown[0].Kind == space.Personal,
	}
	if data.AddTo.Key == "" {
		data.AddTo, err = findSpace(spaces, defaultSpaceKey(r))
		if err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	if len(spaces) > 1 {
		data.Filter = append(data.Filter, spaceChoice{Name: "All", Path: page.RecipesPath, Current: page.Space.Key == ""})
		for _, sp := range spaces {
			data.Filter = append(data.Filter, spaceChoice{Name: sp.Name, Path: filteredRecipesPath(sp.Key), Current: sp.Key == page.Space.Key})
		}
	}
	s.render(w, r, http.StatusOK, "recipes.html", data)
}

func recipeRows(recipes []recipe.Recipe, spaces []space.Space, defaultKey string) []recipeRow {
	place := make(map[string]int, len(spaces))
	for i, sp := range spaces {
		place[sp.ID] = i
	}
	var dishes [][]recipe.Recipe
	byLink := map[string][]int{}
	seen := map[[2]string]int{}
	for _, rec := range recipes {
		if rec.Link == "" {
			dishes = append(dishes, []recipe.Recipe{rec})
			continue
		}
		key := recipe.LinkKey(rec.Link)
		// Why: a row opens one recipe per space, so a space's nth recipe with
		// a link joins the nth row with that link, the newest without that
		// space. A second one in the same space gets its own row, or Recipes
		// would have no way to open it.
		n := seen[[2]string{key, rec.SpaceID}]
		seen[[2]string{key, rec.SpaceID}]++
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
		for j, rec := range dish {
			sp := spaces[place[rec.SpaceID]]
			names[j] = sp.Name
			if sp.Key == defaultKey {
				open = rec
			}
		}
		rows[i] = recipeRow{Path: recipePath(spaces[place[open.SpaceID]].Key, open.TID), Title: open.Title, Site: site(open.Link)}
		if len(spaces) > 1 {
			rows[i].SpaceNames = strings.Join(names, " · ")
		}
	}
	return rows
}

type recipeForm struct {
	TID         tid.TID
	Title, Link string
	validator.Validator
}

type addRecipePage struct {
	appPage
	Form recipeForm
}

func (s *Server) addRecipeHandler(w http.ResponseWriter, r *http.Request) {
	page := newAppPage(r, pageUnder(navRecipes))
	s.render(w, r, http.StatusOK, "add_recipe.html", addRecipePage{appPage: page, Form: recipeForm{TID: tid.New()}})
}

func (s *Server) addRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	page := newAppPage(r, pageUnder(navRecipes))
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	form := recipeForm{
		TID:   id,
		Title: strings.TrimSpace(r.PostForm.Get("title")),
		Link:  strings.TrimSpace(r.PostForm.Get("link")),
	}
	form.CheckField(validator.NotBlank(form.Title), "title", "Give the recipe a title.")
	form.CheckField(validator.MaxChars(form.Title, 200), "title", "Make the title 200 characters or fewer.")
	link := ""
	if form.Link != "" {
		var ok bool
		link, ok = recipe.ParseLink(form.Link)
		form.CheckField(ok, "link", "That isn't a web address. Paste the link to the recipe.")
		form.CheckField(validator.MaxChars(form.Link, 2000), "link", "That link is too long. Paste a link of 2,000 characters or fewer.")
	}
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "add_recipe.html", addRecipePage{appPage: page, Form: form})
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
		s.render(w, r, http.StatusConflict, "add_recipe.html", addRecipePage{appPage: page, Form: form})
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, recipePath(page.Space.Key, id), http.StatusSeeOther)
}

type recipePage struct {
	appPage
	Recipe    recipe.Recipe
	Site      string
	AddedDate string
}

func (s *Server) recipeHandler(w http.ResponseWriter, r *http.Request) {
	page := newAppPage(r, pageUnder(navRecipes))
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
	s.render(w, r, http.StatusOK, "recipe.html", recipePage{
		appPage:   page,
		Recipe:    rec,
		Site:      site(rec.Link),
		AddedDate: shownDate(rec.CreatedAt.UTC(), time.Now().UTC()),
	})
}

func site(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// Why: the date shown when the page script doesn't run; the script replaces
// it with the date in the reader's time zone.
func shownDate(t, now time.Time) string {
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}
