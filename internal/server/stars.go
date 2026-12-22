package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type starsForm struct {
	TID         tid.TID
	Stars, Note string
	validator.Validator
}

type starsPage struct {
	cookPage
	Form starsForm
}

func (s *Server) starsHandler(w http.ResponseWriter, r *http.Request) {
	var page starsPage
	var err error
	page.cookPage, err = s.newCookPage(r, formUnder(navRecipes))
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Form.TID = tid.New()
	if yours := page.YourReaction(); yours != nil {
		page.Form = starsForm{TID: yours.TID, Note: yours.Note}
		if yours.Stars != 0 {
			page.Form.Stars = strconv.Itoa(yours.Stars)
		}
	}
	s.render(w, r, http.StatusOK, "stars.html", page)
}

func (s *Server) starsFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	var page starsPage
	page.cookPage, err = s.newCookPage(r, formUnder(navRecipes))
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Form = starsForm{TID: id, Stars: r.PostForm.Get("stars"), Note: strings.TrimSpace(r.PostForm.Get("note"))}
	form := &page.Form
	form.CheckField(form.Stars != "" || form.Note != "", "stars", "Pick your stars or write a note.")
	stars := checkReaction(&form.Validator, form.Stars, form.Note)
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "stars.html", page)
		return
	}

	err = s.cooks.SaveReaction(r.Context(), cook.Reaction{
		SpaceID: page.Space.ID, TID: id, AuthorID: page.Account.ID, CookTID: page.Cook.TID, Stars: stars, Note: form.Note,
	})
	if errors.Is(err, cook.ErrNotYourReaction) {
		http.Error(w, "You can only change your own stars.", http.StatusForbidden)
		return
	}
	if errors.Is(err, cook.ErrAlreadyReacted) {
		page.Reactions, err = s.cooks.ListReactions(r.Context(), page.Space.ID, page.Cook.TID)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		// Why: the same TID is a double tap, already saved. A different one is an
		// old form, and saving it would replace a note you can't see from here.
		if yours := page.YourReaction(); yours.TID != id {
			form.TID = yours.TID
			form.AddNonFieldError("You already have stars or a note on this cook. Save again to replace them.")
			s.render(w, r, http.StatusConflict, "stars.html", page)
			return
		}
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, cookPath(page.Space.Key, page.Cook.TID), http.StatusSeeOther)
}

func checkReaction(v *validator.Validator, typedStars, note string) (stars int) {
	v.CheckField(validator.MaxChars(note, 2000), "note", "Make your note 2,000 characters or fewer.")
	if typedStars == "" {
		return 0
	}
	stars, err := strconv.Atoi(typedStars)
	v.CheckField(err == nil && stars >= 1 && stars <= 5, "stars", "Pick 1 to 5 stars.")
	return stars
}
