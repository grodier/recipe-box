package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type cookForm struct {
	TID         tid.TID
	Recipe      tid.TID
	Title, Link string
	Date        string
	CookedBy    []string
	Changes     string
	validator.Validator
}

func (f cookForm) Cooked(accountID string) bool { return slices.Contains(f.CookedBy, accountID) }

type logCookPage struct {
	appPage
	Origin       cookOrigin
	Spaces       []space.Space
	Recipes      []recipe.Recipe
	Members      []account.Account
	SpaceChanged bool
	DateIsUTC    bool
	Form         cookForm
}

// Why: a cook opened from a recipe's page is always for that recipe, and the
// form comes back that way after an error, so where it was opened decides it.
type cookOrigin struct {
	Path, Name string
	nav        navLink
	space      space.Space
	Recipe     recipe.Recipe
}

// Why: from comes from the address, so only pages of this site that you can
// open are followed; anything else goes to Recipes.
func (s *Server) cookOrigin(ctx context.Context, from string, spaces []space.Space) (cookOrigin, error) {
	recipes := cookOrigin{Path: "/recipes", Name: "Recipes", nav: navRecipes}
	switch from {
	case "/calendar":
		return cookOrigin{Path: from, Name: "Calendar", nav: navCalendar}, nil
	case "/discover":
		return cookOrigin{Path: from, Name: "Discover", nav: navDiscover}, nil
	case "/settings":
		return cookOrigin{Path: from, Name: "Settings", nav: navSettings}, nil
	}
	if key, ok := strings.CutPrefix(from, "/recipes?space="); ok {
		if sp, err := findSpace(spaces, key); err == nil {
			recipes.Path, recipes.space = filteredRecipesPath(sp.Key), sp
		}
		return recipes, nil
	}
	rest, _ := strings.CutPrefix(from, "/spaces/")
	key, record, isRecord := strings.Cut(rest, "/")
	sp, err := findSpace(spaces, key)
	if err != nil {
		return recipes, nil
	}
	if !isRecord {
		return cookOrigin{Path: spacePath(sp.Key), Name: sp.Name, nav: navSettings, space: sp}, nil
	}
	kind, name, _ := strings.Cut(record, "/")
	id, err := tid.Parse(name)
	if err != nil {
		return recipes, nil
	}
	switch kind {
	case "cooks":
		return cookOrigin{Path: cookPath(sp.Key, id), Name: "Cook", nav: navRecipes, space: sp}, nil
	case "recipes":
		rec, err := s.recipes.Get(ctx, sp.ID, id)
		if errors.Is(err, recipe.ErrNotFound) {
			return recipes, nil
		}
		return cookOrigin{Path: recipePath(sp.Key, id), Name: rec.Title, nav: navRecipes, space: sp, Recipe: rec}, err
	}
	return recipes, nil
}

func (s *Server) logCookPage(r *http.Request, from string) (logCookPage, error) {
	a, _ := currentAccount(r)
	spaces, err := s.spaces.List(r.Context(), a.ID)
	if err != nil {
		return logCookPage{}, err
	}
	origin, err := s.cookOrigin(r.Context(), from, spaces)
	if err != nil {
		return logCookPage{}, err
	}
	return logCookPage{appPage: newAppPage(r, formUnder(origin.nav)), Origin: origin, Spaces: spaces}, nil
}

func (s *Server) loadChoices(ctx context.Context, page *logCookPage) error {
	var err error
	page.Recipes, err = s.recipes.List(ctx, []string{page.Space.ID})
	if err != nil {
		return err
	}
	page.Members, err = s.spaces.Members(ctx, page.Space.ID)
	return err
}

func (s *Server) logCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.logCookPage(r, r.URL.Query().Get("from"))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Space = page.Origin.space
	if page.Space.Key == "" {
		page.Space = defaultSpace(page.Spaces)
	}
	if err := s.loadChoices(r.Context(), &page); err != nil {
		s.serverError(w, r, err)
		return
	}
	page.DateIsUTC = true
	page.Form = cookForm{
		TID:      tid.New(),
		Date:     time.Now().UTC().Format(time.DateOnly),
		CookedBy: []string{page.Account.ID},
	}
	s.render(w, r, http.StatusOK, "log_cook.html", page)
}

func (s *Server) logCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page, err := s.logCookPage(r, r.PostForm.Get("from"))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Space, err = findSpace(page.Spaces, r.PostForm.Get("space"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	if err := s.loadChoices(r.Context(), &page); err != nil {
		s.serverError(w, r, err)
		return
	}
	form := cookForm{
		TID:    id,
		Recipe: tid.TID(r.PostForm.Get("recipe")),
		Title:  strings.TrimSpace(r.PostForm.Get("title")),
		Link:   strings.TrimSpace(r.PostForm.Get("link")),
		Date:   r.PostForm.Get("date"),
		// Why: browsers send a new line as two characters but count it as one
		// towards maxlength.
		Changes: strings.TrimSpace(strings.ReplaceAll(r.PostForm.Get("changes"), "\r\n", "\n")),
	}
	var cookedBy []account.Account
	for _, m := range page.Members {
		if slices.Contains(r.PostForm["cooked_by"], m.ID) {
			cookedBy = append(cookedBy, m)
			form.CookedBy = append(form.CookedBy, m.ID)
		}
	}

	// Why: the recipes and members on the form are those of the space it was
	// shown with, so a new space needs the form again before it can be saved.
	if r.PostForm.Get("shown_space") != page.Space.Key {
		form.Recipe = ""
		if len(form.CookedBy) == 0 {
			form.CookedBy = []string{page.Account.ID}
		}
		page.SpaceChanged, page.Form = true, form
		s.render(w, r, http.StatusOK, "log_cook.html", page)
		return
	}

	date, err := time.Parse(time.DateOnly, form.Date)
	form.CheckField(err == nil, "date", "Pick the day it was cooked.")
	form.CheckField(len(cookedBy) > 0, "cooked_by", "Pick who cooked.")
	form.CheckField(validator.MaxChars(form.Changes, 2000), "changes", "Make the changes 2,000 characters or fewer.")
	c := cook.Cook{
		SpaceID: page.Space.ID, TID: id, AuthorID: page.Account.ID, RecipeTID: form.Recipe,
		Date: date, CookedBy: cookedBy, Changes: form.Changes,
	}
	var newRecipe *recipe.Recipe
	if form.Recipe == "" {
		link := checkRecipe(&form.Validator, form.Title, form.Link)
		newRecipe = &recipe.Recipe{SpaceID: c.SpaceID, TID: id, AuthorID: c.AuthorID, Title: form.Title, Link: link}
		c.RecipeTID = id
	} else {
		inSpace := slices.ContainsFunc(page.Recipes, func(rec recipe.Recipe) bool { return rec.TID == form.Recipe })
		form.CheckField(inSpace, "recipe", "That recipe isn't in this space any more. Pick another.")
	}
	if !form.Valid() {
		page.Form = form
		s.render(w, r, http.StatusUnprocessableEntity, "log_cook.html", page)
		return
	}

	err = s.cooks.Create(r.Context(), c, newRecipe)
	if errors.Is(err, cook.ErrDuplicateTID) {
		saved, err := s.cooks.Get(r.Context(), c.SpaceID, id)
		if err != nil && !errors.Is(err, cook.ErrNotFound) {
			s.serverError(w, r, err)
			return
		}
		// Why: the same person saving the same form again, after a double tap
		// or a retry, has already logged this cook.
		if err == nil && saved.AuthorID == page.Account.ID {
			http.Redirect(w, r, page.Origin.Path, http.StatusSeeOther)
			return
		}
		form.TID = tid.New()
		form.AddNonFieldError("That didn't save. Please save again.")
		page.Form = form
		s.render(w, r, http.StatusConflict, "log_cook.html", page)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, page.Origin.Path, http.StatusSeeOther)
}

type cookPage struct {
	appPage
	Recipe   recipe.Recipe
	Cook     cook.Cook
	Date     string
	CookedBy string
}

func (s *Server) cookHandler(w http.ResponseWriter, r *http.Request) {
	page := cookPage{appPage: newAppPage(r, pageUnder(navRecipes))}
	id, err := tid.Parse(chi.URLParam(r, "tid"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	page.Cook, err = s.cooks.Get(r.Context(), page.Space.ID, id)
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Recipe, err = s.recipes.Get(r.Context(), page.Space.ID, page.Cook.RecipeTID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Date = page.Cook.Date.Format("Monday ") + shownDate(page.Cook.Date, time.Now().UTC())
	page.CookedBy = names(page.Cook.CookedBy)
	s.render(w, r, http.StatusOK, "cook.html", page)
}

func names(people []account.Account) string {
	all := make([]string, len(people))
	for i, a := range people {
		all[i] = a.Name
	}
	if len(all) < 2 {
		return strings.Join(all, "")
	}
	last := len(all) - 1
	return strings.Join(all[:last], ", ") + " and " + all[last]
}

func cookCount(n int) string {
	switch n {
	case 0:
		return "not cooked yet"
	case 1:
		return "cooked once"
	case 2:
		return "cooked twice"
	default:
		return "cooked " + strconv.Itoa(n) + " times"
	}
}
