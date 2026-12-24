package server

import (
	"errors"
	"net/http"
	"time"
)

var errNotYourCook = errors.New("the cook is someone else's")

type editCookForm struct {
	noteForm
	Date string
}

type editCookPage struct {
	cookPage
	Form editCookForm
}

func (s *Server) newEditCookPage(r *http.Request, from string) (editCookPage, error) {
	page, err := s.newCookPage(r, from, formUnder(navRecipes))
	if err != nil {
		return editCookPage{}, err
	}
	if page.Cook.AuthorID != page.Account.ID {
		return editCookPage{}, errNotYourCook
	}
	form := editCookForm{noteForm: newNoteForm(page.Reactions.Yours), Date: page.Cook.Date.Format(time.DateOnly)}
	return editCookPage{cookPage: page, Form: form}, nil
}

func (s *Server) editCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newEditCookPage(r, r.URL.Query().Get("from"))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "edit_cook.html", page)
}

func (s *Server) editCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	page, err := s.newEditCookPage(r, r.PostForm.Get("from"))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	note, err := sentNote(r)
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page.Form = editCookForm{noteForm: note, Date: r.PostForm.Get("date")}
	form := &page.Form
	date := checkDate(&form.Validator, form.Date, s.now().UTC())
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "edit_cook.html", page)
		return
	}
	// Why: changing only the date mustn't touch a note saved since on
	// another device.
	if form.Note != form.OpenedWith {
		form.checkNoNewerNote(page.Reactions.Yours.Note)
		if !form.Valid() {
			s.render(w, r, http.StatusConflict, "edit_cook.html", page)
			return
		}
		if err := s.saveNote(r.Context(), page.cookPage, form.noteForm); err != nil {
			s.cookError(w, r, err)
			return
		}
	}
	if err := s.cooks.SaveDate(r.Context(), page.Space.ID, page.Cook.TID, date); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, page.CookPath(), http.StatusSeeOther)
}
