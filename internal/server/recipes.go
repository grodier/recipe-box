package server

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

func recipePath(key string, id tid.TID) string {
	return recipesPath(key) + "/" + string(id)
}

type recipeForm struct {
	// Why: made when the form first loads, so saving it twice makes one
	// recipe.
	TID         tid.TID
	Title, Link string
	validator.Validator
}

type newRecipePage struct {
	loggedInPage
	Form recipeForm
}

func (s *Server) newRecipeHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLoggedInPage(r, chi.URLParam(r, "key"), "recipes")
	if errors.Is(err, space.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "recipe_new.html", newRecipePage{loggedInPage: page, Form: recipeForm{TID: tid.New()}})
}

func (s *Server) newRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	page, err := s.newLoggedInPage(r, key, "recipes")
	if errors.Is(err, space.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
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
	form.CheckField(validator.MaxChars(form.Title, recipe.MaxTitle), "title", "Make the title 200 characters or fewer.")
	link := ""
	if form.Link != "" {
		var ok bool
		link, ok = recipe.ParseLink(form.Link)
		form.CheckField(ok, "link", "That isn't a web address. Paste the link to the recipe.")
		form.CheckField(validator.MaxChars(link, recipe.MaxLink), "link", "That link is too long. Paste a link of 2,000 characters or fewer.")
	}
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "recipe_new.html", newRecipePage{loggedInPage: page, Form: form})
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
			http.Redirect(w, r, recipePath(key, id), http.StatusSeeOther)
			return
		}
		form.TID = tid.New()
		form.AddNonFieldError("That didn't save. Please save again.")
		s.render(w, r, http.StatusConflict, "recipe_new.html", newRecipePage{loggedInPage: page, Form: form})
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, recipePath(key, id), http.StatusSeeOther)
}

type recipePage struct {
	loggedInPage
	Recipe recipe.Recipe
	Site   string
	// Why: the page script shows AddedAt in the reader's time zone; without
	// the script, AddedOn, its UTC date, shows.
	AddedAt, AddedOn string
}

func (s *Server) recipeHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLoggedInPage(r, chi.URLParam(r, "key"), "recipes")
	if errors.Is(err, space.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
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
	added := rec.CreatedAt.UTC()
	s.render(w, r, http.StatusOK, "recipe.html", recipePage{
		loggedInPage: page,
		Recipe:       rec,
		Site:         site(rec.Link),
		AddedAt:      added.Format(time.RFC3339),
		AddedOn:      dayMonth(added, time.Now().UTC()),
	})
}

func site(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func dayMonth(t, now time.Time) string {
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}
