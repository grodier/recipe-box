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

type notesForm struct {
	TID         tid.TID
	Stars, Note string
	validator.Validator
}

type notesPage struct {
	cookPage
	Form notesForm
}

func (s *Server) notesHandler(w http.ResponseWriter, r *http.Request) {
	var page notesPage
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
		page.Form = notesForm{TID: yours.TID, Note: yours.Note}
		if yours.Stars != 0 {
			page.Form.Stars = strconv.Itoa(yours.Stars)
		}
	}
	s.render(w, r, http.StatusOK, "notes.html", page)
}

func (s *Server) notesFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	var page notesPage
	page.cookPage, err = s.newCookPage(r, formUnder(navRecipes))
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Form = notesForm{TID: id, Stars: r.PostForm.Get("stars"), Note: strings.TrimSpace(r.PostForm.Get("note"))}
	form := &page.Form
	form.CheckField(form.Stars != "" || form.Note != "", "stars", "Pick your stars or write a note.")
	stars := checkReaction(&form.Validator, form.Stars, form.Note)
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "notes.html", page)
		return
	}

	err = s.cooks.SaveReaction(r.Context(), cook.Reaction{
		SpaceID: page.Space.ID, TID: id, AuthorID: page.Account.ID, CookTID: page.Cook.TID, Stars: stars, Note: form.Note,
	})
	if errors.Is(err, cook.ErrNotYourReaction) {
		http.Error(w, "You can only change your own notes.", http.StatusForbidden)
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
			s.render(w, r, http.StatusConflict, "notes.html", page)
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
	v.CheckField(validator.MaxChars(note, 2000), "note", "Make your notes 2,000 characters or fewer.")
	if typedStars == "" {
		return 0
	}
	stars, err := strconv.Atoi(typedStars)
	v.CheckField(err == nil && stars >= 1 && stars <= 5, "stars", "Pick 1 to 5 stars.")
	return stars
}
