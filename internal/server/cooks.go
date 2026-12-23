package server

import (
	"errors"
	"net/http"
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

type cookForm struct {
	TID         tid.TID
	RecipeTID   tid.TID
	Title, Link string
	Date        string
	Stars       int
	Note        string
	validator.Validator
}

type logCookPage struct {
	appPage
	From        fromPage
	Today       time.Time
	DateIsGuess bool
	Spaces      []space.Space
	Recipes     []recipe.Recipe
	SpaceNotice string
	Form        cookForm
}

func (p logCookPage) OffersSelectedDay() bool {
	yesterday := p.Today.AddDate(0, 0, -1)
	return !p.From.SelectedDay.IsZero() && p.From.SelectedDay.Before(yesterday)
}

func (p logCookPage) SelectedDayName() string {
	if p.From.SelectedDay.Year() == p.Today.Year() {
		return p.From.SelectedDay.Format("Mon 2 Jan")
	}
	return p.From.SelectedDay.Format("Mon 2 Jan 2006")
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
	page := logCookPage{appPage: s.newAppPage(r, formUnder(opened.nav)), From: opened, Today: s.today(r), Spaces: spaces}
	page.Space = opened.space
	if spaceKey != "" {
		page.Space, err = findSpace(spaces, spaceKey)
		if err != nil {
			return logCookPage{}, err
		}
	}
	page.Recipes, err = s.recipes.List(r.Context(), []string{page.Space.ID})
	return page, err
}

func (s *Server) logCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLogCookPage(r, r.URL.Query().Get("from"), "")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	date, err := time.Parse(time.DateOnly, r.URL.Query().Get("date"))
	if err != nil || date.After(page.Today) {
		date, page.DateIsGuess = page.Today, true
	}
	page.Form = cookForm{TID: tid.New(), Date: date.Format(time.DateOnly)}
	s.render(w, r, http.StatusOK, "log_cook.html", page)
}

func (s *Server) logCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	stars, ok := sentStars(r)
	if err != nil || !ok || r.PostForm.Get("space") == "" {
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
		Stars:     stars,
		Note:      strings.TrimSpace(r.PostForm.Get("note")),
	}
	form := &page.Form

	if r.PostForm.Get("shown_space") != page.Space.Key {
		// Why: with the same TID, a second cook saved after going Back would
		// be dropped as a retry.
		form.TID = tid.New()
		page.SpaceNotice = "Showing " + page.Space.Name + "'s recipes. Not saved yet."
		s.render(w, r, http.StatusOK, "log_cook.html", page)
		return
	}

	c, newRecipe, reaction := page.checkForm(s.now().UTC())
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "log_cook.html", page)
		return
	}

	err = s.cooks.Create(r.Context(), c, newRecipe, reaction)
	if errors.Is(err, cook.ErrDuplicateTID) {
		saved, err := s.cooks.Get(r.Context(), c.SpaceID, id)
		if err != nil && !errors.Is(err, cook.ErrNotFound) {
			s.serverError(w, r, err)
			return
		}
		// Why: a double tap or a retry sends the same form twice.
		if err == nil && saved.AuthorID == page.Account.ID {
			s.redirectWithCookSaved(w, r, page, saved.Date)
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
	s.redirectWithCookSaved(w, r, page, c.Date)
}

func (s *Server) redirectWithCookSaved(w http.ResponseWriter, r *http.Request, page logCookPage, date time.Time) {
	s.sessions.Put(r.Context(), sessionSavedCookPath, cookPath(page.Space.Key, page.Form.TID))
	http.Redirect(w, r, page.From.pathAfterSaving(date, page.Space.Key), http.StatusSeeOther)
}

func (p *logCookPage) checkForm(now time.Time) (cook.Cook, *recipe.Recipe, *cook.Reaction) {
	form := &p.Form
	date, err := time.Parse(time.DateOnly, form.Date)
	form.CheckField(err == nil, "date", "Pick the day it was cooked.")
	form.CheckField(date.Year() >= 1900, "date", "Check the year.")
	// Why: a date has no time zone, and in the earliest one, UTC+14, today
	// starts 14 hours before it does in UTC.
	form.CheckField(!date.After(now.Add(14*time.Hour)), "date", "Pick today or an earlier day.")
	c := cook.Cook{
		SpaceID: p.Space.ID, TID: form.TID, AuthorID: p.Account.ID, RecipeTID: form.RecipeTID, Date: date,
	}
	var reaction *cook.Reaction
	checkNote(&form.Validator, form.Note)
	if form.Stars != 0 || form.Note != "" {
		reaction = &cook.Reaction{
			SpaceID: c.SpaceID, TID: c.TID, AuthorID: c.AuthorID, CookTID: c.TID, Stars: form.Stars, Note: form.Note,
		}
	}
	if form.RecipeTID != "" {
		inSpace := slices.ContainsFunc(p.Recipes, func(rec recipe.Recipe) bool { return rec.TID == form.RecipeTID })
		form.CheckField(inSpace, "recipe", "That recipe isn't in this space any more. Pick another.")
		return c, nil, reaction
	}
	link := checkRecipe(&form.Validator, form.Title, form.Link)
	c.RecipeTID = form.TID
	return c, &recipe.Recipe{SpaceID: c.SpaceID, TID: form.TID, AuthorID: c.AuthorID, Title: form.Title, Link: link}, reaction
}

type cookPage struct {
	appPage
	Recipe    recipe.Recipe
	Cook      cook.Cook
	Date      string
	Reactions cookReactions
}

type cookReactions struct {
	Yours  cook.Reaction
	Others []cook.Reaction
}

func newCookReactions(reactions []cook.Reaction, yourID string) cookReactions {
	var split cookReactions
	for _, r := range reactions {
		if r.AuthorID == yourID {
			split.Yours = r
		} else {
			split.Others = append(split.Others, r)
		}
	}
	return split
}

func (s *Server) newCookPage(r *http.Request, at navPlace) (cookPage, error) {
	page := cookPage{appPage: s.newAppPage(r, at)}
	id, err := tid.Parse(chi.URLParam(r, "tid"))
	if err != nil {
		return cookPage{}, cook.ErrNotFound
	}
	page.Cook, err = s.cooks.Get(r.Context(), page.Space.ID, id)
	if err != nil {
		return cookPage{}, err
	}
	page.Recipe, err = s.recipes.Get(r.Context(), page.Space.ID, page.Cook.RecipeTID)
	if err != nil {
		return cookPage{}, err
	}
	reactions, err := s.cooks.ListReactions(r.Context(), page.Space.ID, []tid.TID{id})
	page.Reactions = newCookReactions(reactions, page.Account.ID)
	page.Date = page.Cook.Date.Format("Monday ") + shownDate(page.Cook.Date, s.now().UTC())
	return page, err
}

func (s *Server) cookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newCookPage(r, pageUnder(navRecipes))
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "cook.html", page)
}
