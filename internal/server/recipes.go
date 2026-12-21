package server

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type recipesPage struct {
	appPage
	Recipes []recipeRow
}

type recipeRow struct {
	Path, Title, Site string
}

func (s *Server) recipesHandler(w http.ResponseWriter, r *http.Request) {
	page := newAppPage(r, "recipes")
	recipes, err := s.recipes.List(r.Context(), page.Space.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	rows := make([]recipeRow, len(recipes))
	for i, rec := range recipes {
		rows[i] = recipeRow{Path: recipePath(page.Space.Key, rec.TID), Title: rec.Title, Site: site(rec.Link)}
	}
	s.render(w, r, http.StatusOK, "recipes.html", recipesPage{appPage: page, Recipes: rows})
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
	page := newAppPage(r, "recipes")
	page.UnderTab = true
	s.render(w, r, http.StatusOK, "add_recipe.html", addRecipePage{appPage: page, Form: recipeForm{TID: tid.New()}})
}

func (s *Server) addRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	page := newAppPage(r, "recipes")
	page.UnderTab = true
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
	page := newAppPage(r, "recipes")
	page.UnderTab = true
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
