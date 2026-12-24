package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/validator"
)

var errNotYourCook = errors.New("the cook is someone else's")

type editCookForm struct {
	Date string
	validator.Validator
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
	return editCookPage{cookPage: page, Form: editCookForm{Date: page.Cook.Date.Format(time.DateOnly)}}, nil
}

func (s *Server) editCookError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, cook.ErrNotFound):
		http.NotFound(w, r)
	case errors.Is(err, errNotYourCook):
		http.Error(w, "You can only edit a cook you logged.", http.StatusForbidden)
	default:
		s.serverError(w, r, err)
	}
}

func (s *Server) editCookHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newEditCookPage(r, r.URL.Query().Get("from"))
	if err != nil {
		s.editCookError(w, r, err)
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
		s.editCookError(w, r, err)
		return
	}
	form := &page.Form
	form.Date = r.PostForm.Get("date")
	date := checkDate(&form.Validator, form.Date, s.now().UTC())
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "edit_cook.html", page)
		return
	}
	if err := s.cooks.SaveDate(r.Context(), page.Space.ID, page.Cook.TID, date); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, page.CookPath(), http.StatusSeeOther)
}
