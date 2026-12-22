package server

import (
	"errors"
	"net/http"
	"slices"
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
	RecipeTID   tid.TID
	Title, Link string
	Date        string
	CookedBy    []account.Account
	Changes     string
	validator.Validator
}

func (f cookForm) Cooked(accountID string) bool {
	return slices.ContainsFunc(f.CookedBy, func(a account.Account) bool { return a.ID == accountID })
}

type logCookPage struct {
	appPage
	From          fromPage
	Spaces        []space.Space
	Recipes       []recipe.Recipe
	Members       []account.Account
	SpaceChanged  bool
	DateIsDefault bool
	Form          cookForm
}

func (s *Server) newLogCookPage(r *http.Request, from, spaceKey string) (logCookPage, error) {
	a, _ := currentAccount(r)
	spaces, err := s.spaces.List(r.Context(), a.ID)
	if err != nil {
		return logCookPage{}, err
	}
	opened, err := s.findFromPage(r.Context(), from, spaces)
	if err != nil {
		return logCookPage{}, err
	}
	page := logCookPage{appPage: s.newAppPage(r, formUnder(opened.nav)), From: opened, Spaces: spaces}
	page.Space = opened.space
	if spaceKey != "" {
		page.Space, err = findSpace(spaces, spaceKey)
		if err != nil {
			return logCookPage{}, err
		}
	}
	page.Recipes, err = s.recipes.List(r.Context(), []string{page.Space.ID})
	if err != nil {
		return logCookPage{}, err
	}
	page.Members, err = s.spaces.Members(r.Context(), page.Space.ID)
	return page, err
}

func (s *Server) logCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLogCookPage(r, r.URL.Query().Get("from"), "")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.DateIsDefault = true
	page.Form = cookForm{
		TID:      tid.New(),
		Date:     time.Now().UTC().Format(time.DateOnly),
		CookedBy: []account.Account{page.Account},
	}
	s.render(w, r, http.StatusOK, "log_cook.html", page)
}

func (s *Server) logCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil || r.PostForm.Get("space") == "" {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page, err := s.newLogCookPage(r, r.PostForm.Get("from"), r.PostForm.Get("space"))
	if errors.Is(err, space.ErrNotFound) {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Form = cookForm{
		TID:       id,
		RecipeTID: tid.TID(r.PostForm.Get("recipe")),
		Title:     strings.TrimSpace(r.PostForm.Get("title")),
		Link:      strings.TrimSpace(r.PostForm.Get("link")),
		Date:      r.PostForm.Get("date"),
		// Why: browsers send a new line as two characters but count it as one
		// towards maxlength.
		Changes: strings.TrimSpace(strings.ReplaceAll(r.PostForm.Get("changes"), "\r\n", "\n")),
	}
	form := &page.Form
	for _, m := range page.Members {
		if slices.Contains(r.PostForm["cooked_by"], m.ID) {
			form.CookedBy = append(form.CookedBy, m)
		}
	}

	if r.PostForm.Get("shown_space") != page.Space.Key {
		// Why: with the same TID, a second cook saved after going Back would
		// be dropped as a retry.
		form.TID = tid.New()
		if len(form.CookedBy) == 0 {
			form.CookedBy = []account.Account{page.Account}
		}
		page.SpaceChanged = true
		s.render(w, r, http.StatusOK, "log_cook.html", page)
		return
	}

	c, newRecipe := page.checkForm(time.Now().UTC())
	if !form.Valid() {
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
		// Why: a double tap or a retry sends the same form twice.
		if err == nil && saved.AuthorID == page.Account.ID {
			s.redirectWithCookSaved(w, r, page)
			return
		}
		form.TID = tid.New()
		form.AddNonFieldError("That didn't save. Please save again.")
		s.render(w, r, http.StatusConflict, "log_cook.html", page)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.redirectWithCookSaved(w, r, page)
}

func (s *Server) redirectWithCookSaved(w http.ResponseWriter, r *http.Request, page logCookPage) {
	s.sessions.Put(r.Context(), sessionSavedCookPath, cookPath(page.Space.Key, page.Form.TID))
	http.Redirect(w, r, page.From.Path, http.StatusSeeOther)
}

func (p *logCookPage) checkForm(now time.Time) (cook.Cook, *recipe.Recipe) {
	form := &p.Form
	date, err := time.Parse(time.DateOnly, form.Date)
	form.CheckField(err == nil, "date", "Pick the day it was cooked.")
	form.CheckField(date.Year() >= 1900, "date", "Check the year.")
	// Why: the reader's day can start up to 14 hours before UTC's.
	form.CheckField(!date.After(now.Add(14*time.Hour)), "date", "Pick today or an earlier day.")
	form.CheckField(len(form.CookedBy) > 0, "cooked_by", "Pick who cooked.")
	form.CheckField(validator.MaxChars(form.Changes, 2000), "changes", "Make the changes 2,000 characters or fewer.")
	c := cook.Cook{
		SpaceID: p.Space.ID, TID: form.TID, AuthorID: p.Account.ID, RecipeTID: form.RecipeTID,
		Date: date, CookedBy: form.CookedBy, Changes: form.Changes,
	}
	if form.RecipeTID != "" {
		inSpace := slices.ContainsFunc(p.Recipes, func(rec recipe.Recipe) bool { return rec.TID == form.RecipeTID })
		form.CheckField(inSpace, "recipe", "That recipe isn't in this space any more. Pick another.")
		return c, nil
	}
	link := checkRecipe(&form.Validator, form.Title, form.Link)
	c.RecipeTID = form.TID
	return c, &recipe.Recipe{SpaceID: c.SpaceID, TID: form.TID, AuthorID: c.AuthorID, Title: form.Title, Link: link}
}

type cookPage struct {
	appPage
	Recipe   recipe.Recipe
	Cook     cook.Cook
	Date     string
	CookedBy string
}

func (s *Server) cookHandler(w http.ResponseWriter, r *http.Request) {
	page := cookPage{appPage: s.newAppPage(r, pageUnder(navRecipes))}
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
	page.CookedBy = joinNames(page.Cook.CookedBy)
	s.render(w, r, http.StatusOK, "cook.html", page)
}

func joinNames(people []account.Account) string {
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
