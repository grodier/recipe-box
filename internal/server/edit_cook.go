package server

import (
	"net/http"
	"time"
)

type editCookForm struct {
	noteForm
	Date, OpenedDate string
}

type editCookPage struct {
	cookPage
	Form editCookForm
}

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

func (s *Server) editCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.ownCookPage(r, r.URL.Query().Get("from"))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	date := page.Cook.Date.Format(time.DateOnly)
	form := editCookForm{noteForm: newNoteForm(page.Reactions.Yours), Date: date, OpenedDate: date}
	s.render(w, r, http.StatusOK, "edit_cook.html", editCookPage{cookPage: page, Form: form})
}

func (s *Server) editCookFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	var page editCookPage
	var err error
	page.cookPage, err = s.ownCookPage(r, r.PostForm.Get("from"))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	note, err := sentNote(r)
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	page.Form = editCookForm{noteForm: note, Date: r.PostForm.Get("date"), OpenedDate: r.PostForm.Get("opened_date")}
	form := &page.Form
	date := checkDate(&form.Validator, form.Date, s.now().UTC())
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "edit_cook.html", page)
		return
	}
	// Why: changing only the note or only the date mustn't undo the other if
	// it was changed since on another device.
	if form.Note != form.OpenedNote {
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
	if form.Date != form.OpenedDate {
		if err := s.cooks.SaveDate(r.Context(), page.Space.ID, page.Cook.TID, date); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	http.Redirect(w, r, page.CookPath(), http.StatusSeeOther)
}
