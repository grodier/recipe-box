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
	Spaces  []space.Space
	Recipes []recipeRow
}

// AddRecipePath opens Add recipe on the space Recipes is filtered to, else
// on your default space, with Cancel back here.
func (p recipesPage) AddRecipePath() string {
	q := url.Values{"from": {"/recipes"}}
	if p.Space.Key != "" {
		q.Set("space", p.Space.Key)
		q.Set("from", filteredRecipesPath(p.Space.Key))
	}
	return "/recipes/new?" + q.Encode()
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
	s.render(w, r, http.StatusOK, "recipes.html", recipesPage{
		appPage: page,
		Spaces:  spaces,
		Recipes: recipeRows(recipes, shown),
	})
}

func recipeRows(recipes []recipe.Recipe, spaces []space.Space) []recipeRow {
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
		for j, rec := range dish {
			sp := spaces[place[rec.SpaceID]]
			names[j] = sp.Name
			if sp.Default {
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
	Space       string
	Title, Link string
	validator.Validator
}

type addRecipePage struct {
	appPage
	Spaces []space.Space
	Cancel string
	Form   recipeForm
}

func (s *Server) addRecipeHandler(w http.ResponseWriter, r *http.Request) {
	page := addRecipePage{appPage: newAppPage(r, pageUnder(navRecipes))}
	var err error
	page.Spaces, err = s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	q := r.URL.Query()
	start := defaultSpace(page.Spaces)
	if q.Has("space") {
		start, err = findSpace(page.Spaces, q.Get("space"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
	}
	page.Cancel = cancelPath(q.Get("from"), page.Spaces)
	page.Form = recipeForm{TID: tid.New(), Space: start.Key}
	s.render(w, r, http.StatusOK, "add_recipe.html", page)
}

func (s *Server) addRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	page := addRecipePage{appPage: newAppPage(r, pageUnder(navRecipes))}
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
	sp, err := findSpace(page.Spaces, r.PostForm.Get("space"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page.Cancel = cancelPath(r.PostForm.Get("from"), page.Spaces)
	form := recipeForm{
		TID:   id,
		Space: sp.Key,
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
		page.Form = form
		s.render(w, r, http.StatusUnprocessableEntity, "add_recipe.html", page)
		return
	}

	err = s.recipes.Create(r.Context(), recipe.Recipe{
		SpaceID: sp.ID, TID: id, AuthorID: page.Account.ID, Title: form.Title, Link: link,
	})
	if errors.Is(err, recipe.ErrDuplicateTID) {
		saved, err := s.recipes.Get(r.Context(), sp.ID, id)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		// Why: the same person saving the same form again, after a double
		// tap or a retry, gets the recipe they already saved.
		if saved.AuthorID == page.Account.ID {
			http.Redirect(w, r, recipePath(sp.Key, id), http.StatusSeeOther)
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
	http.Redirect(w, r, recipePath(sp.Key, id), http.StatusSeeOther)
}

func (s *Server) oldAddRecipeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/recipes/new?"+url.Values{"space": {currentSpace(r).Key}}.Encode(), http.StatusSeeOther)
}

// Why: from comes from the address, so Cancel goes there only when it's a
// page the form is opened from. Any other value could send Cancel off the
// site or to a page you can't open.
func cancelPath(from string, spaces []space.Space) string {
	if key, ok := strings.CutPrefix(from, "/recipes?space="); ok {
		if sp, err := findSpace(spaces, key); err == nil {
			return filteredRecipesPath(sp.Key)
		}
	}
	return "/recipes"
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
