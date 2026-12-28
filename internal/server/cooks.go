package server

import (
	"context"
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
	TID       tid.TID
	RecipeTID tid.TID
	recipeFields
	Date  string
	Stars int
	Note  string
	validator.Validator
}

type logCookPage struct {
	appPage
	From        fromPage
	Spaces      []space.Space
	Recipes     []recipe.Recipe
	SpaceNotice string
	Form        cookForm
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
	return page, err
}

func (s *Server) logCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newLogCookPage(r, r.URL.Query().Get("from"), "")
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	date, err := time.Parse(time.DateOnly, r.URL.Query().Get("date"))
	if today := s.today(r); err != nil || date.After(today) {
		date = today
	}
	page.Form = cookForm{TID: tid.New(), Date: date.Format(time.DateOnly)}
	s.render(w, r, http.StatusOK, "log_cook.html", page)
}

func (s *Server) logCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		s.formError(w, r, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	stars, ok := sentStars(r)
	if err != nil || !ok || r.PostForm.Get("space") == "" {
		s.unreadableForm(w, r)
		return
	}
	page, err := s.newLogCookPage(r, r.PostForm.Get("from"), r.PostForm.Get("space"))
	if errors.Is(err, space.ErrNotFound) {
		s.unreadableForm(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Form = cookForm{
		TID:          id,
		RecipeTID:    tid.TID(r.PostForm.Get("recipe")),
		recipeFields: sentRecipeFields(r),
		Date:         r.PostForm.Get("date"),
		Stars:        stars,
		Note:         strings.TrimSpace(r.PostForm.Get("note")),
	}
	form := &page.Form

	if r.PostForm.Get("shown_space") != page.Space.Key {
		// Why: with the same TID, a second cook saved after going Back would
		// be asked about instead of saved.
		form.TID = tid.New()
		page.SpaceNotice = "Showing " + page.Space.Name + "'s recipes. Not saved yet."
		s.render(w, r, http.StatusOK, "log_cook.html", page)
		return
	}

	if r.PostForm.Has("fetch") {
		s.fetchDetails(r.Context(), &form.Validator, &form.recipeFields)
		s.render(w, r, formStatus(form.Validator), "log_cook.html", page)
		return
	}

	c, newRecipe, reaction := page.checkForm(s.latestAllowedDate(r))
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
		message := "That didn't save. Please save again."
		if err == nil && saved.AuthorID == page.Account.ID {
			sameRecipe, err := s.isSavedRecipe(r.Context(), saved, c, newRecipe)
			if err != nil {
				s.serverError(w, r, err)
				return
			}
			same, err := s.isSavedCook(r.Context(), saved, c, page.Form)
			if err != nil {
				s.serverError(w, r, err)
				return
			}
			// Why: a double tap or a retry sends the same form twice, but going
			// Back can send another cook with a TID already saved.
			if sameRecipe && same {
				s.redirectWithCookSaved(w, r, page, saved.Date)
				return
			}
			// Why: the first save added the typed recipe, so saving it as new
			// again would make a second copy.
			if sameRecipe {
				form.RecipeTID, form.recipeFields = saved.RecipeTID, recipeFields{}
			}
			message = "This form already saved a cook, with different details. Save again to log this as another cook."
		}
		form.TID = tid.New()
		form.AddNonFieldError(message)
		s.render(w, r, http.StatusConflict, "log_cook.html", page)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.redirectWithCookSaved(w, r, page, c.Date)
}

func (s *Server) isSavedRecipe(ctx context.Context, saved, c cook.Cook, newRecipe *recipe.Recipe) (bool, error) {
	if saved.RecipeTID != c.RecipeTID || newRecipe == nil {
		return saved.RecipeTID == c.RecipeTID, nil
	}
	// Why: this form saved the first version; any later one is an edit.
	savedRecipe, err := s.recipes.GetFirstVersion(ctx, saved.SpaceID, saved.RecipeTID)
	if err != nil {
		return false, err
	}
	return sameDetails(savedRecipe, *newRecipe), nil
}

func (s *Server) isSavedCook(ctx context.Context, saved, c cook.Cook, form cookForm) (bool, error) {
	if !saved.Date.Equal(c.Date) {
		return false, nil
	}
	reactions, err := s.cooks.ListReactions(ctx, []cook.Cook{saved})
	if err != nil {
		return false, err
	}
	yours := newCookReactions(reactions, c.AuthorID).Yours
	return yours.Stars == form.Stars && yours.Note == form.Note, nil
}

func (s *Server) redirectWithCookSaved(w http.ResponseWriter, r *http.Request, page logCookPage, date time.Time) {
	landing := page.From.pathOnDay(date, page.Space.Key)
	s.sessions.Put(r.Context(), sessionSavedCookPath, cookPathFrom(page.Space.Key, page.Form.TID, landing))
	http.Redirect(w, r, landing, http.StatusSeeOther)
}

func (p *logCookPage) checkForm(latestAllowed time.Time) (cook.Cook, *recipe.Recipe, *cook.Reaction) {
	form := &p.Form
	date := checkDate(&form.Validator, form.Date, latestAllowed)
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
	rec := checkRecipe(&form.Validator, form.recipeFields)
	rec.SpaceID, rec.TID, rec.AuthorID = c.SpaceID, form.TID, c.AuthorID
	c.RecipeTID = form.TID
	return c, &rec, reaction
}

func checkDate(v *validator.Validator, value string, latestAllowed time.Time) time.Time {
	date, err := time.Parse(time.DateOnly, value)
	v.CheckField(err == nil, "date", "Pick the day it was cooked.")
	v.CheckField(date.Year() >= 1900, "date", "Check the year.")
	v.CheckField(!date.After(latestAllowed), "date", "Pick today or an earlier day.")
	return date
}

type cookPage struct {
	appPage
	From      fromPage
	Cook      cook.Cook
	Date      string
	Reactions cookReactions
}

func (p cookPage) CookPath() string { return cookPathFrom(p.Space.Key, p.Cook.TID, p.From.Path) }

func (p cookPage) EditPath() string {
	return withFrom(cookPath(p.Space.Key, p.Cook.TID)+"/edit", p.From.Path)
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

func (s *Server) newCookPage(r *http.Request, from string, at navPlace) (cookPage, error) {
	page := cookPage{appPage: s.newAppPage(r, at)}
	id, err := tid.Parse(chi.URLParam(r, "tid"))
	if err != nil {
		return cookPage{}, cook.ErrNotFound
	}
	page.Cook, err = s.cooks.Get(r.Context(), page.Space.ID, id)
	if err != nil {
		return cookPage{}, err
	}
	reactions, err := s.cooks.ListReactions(r.Context(), []cook.Cook{page.Cook})
	if err != nil {
		return cookPage{}, err
	}
	page.Reactions = newCookReactions(reactions, page.Account.ID)
	day := shownDate(page.Cook.Date, s.today(r))
	page.Date = page.Cook.Date.Format("Monday ") + day
	if calendar, ok := fromCalendar(from, []space.Space{page.Space}); ok {
		page.From = calendar
		page.From.Path, page.From.Name = calendar.pathOnDay(page.Cook.Date, page.Space.Key), day
		page.nav.link = navCalendar
	}
	return page, nil
}

var errNotYourCook = errors.New("the cook is someone else's")

func (s *Server) ownCookPage(r *http.Request, from string) (cookPage, error) {
	page, err := s.newCookPage(r, from, formUnder(navRecipes))
	if err != nil {
		return cookPage{}, err
	}
	if page.Cook.AuthorID != page.Account.ID {
		return cookPage{}, errNotYourCook
	}
	return page, nil
}

func (s *Server) cookError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, cook.ErrNotFound):
		s.notFound(w, r)
	case errors.Is(err, errNotYourCook):
		s.renderError(w, r, http.StatusForbidden, errorPage{
			Title:   "That cook isn't yours",
			Message: "You can only edit or delete a cook you logged.",
		})
	case errors.Is(err, cook.ErrNotYourReaction):
		s.renderError(w, r, http.StatusForbidden, errorPage{
			Title:   "That note isn't yours",
			Message: "You can only change your own note.",
		})
	default:
		s.serverError(w, r, err)
	}
}

func (s *Server) cookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newCookPage(r, r.URL.Query().Get("from"), pageUnder(navRecipes))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "cook.html", page)
}
