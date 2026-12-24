package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type noteForm struct {
	TID        tid.TID
	Note       string
	OpenedWith string
	validator.Validator
}

type notePage struct {
	cookPage
	Form noteForm
}

func newNoteForm(yours cook.Reaction) noteForm {
	form := noteForm{TID: yours.TID, Note: yours.Note, OpenedWith: yours.Note}
	if form.TID == "" {
		form.TID = tid.New()
	}
	return form
}

func sentNote(r *http.Request) (noteForm, error) {
	id, err := tid.Parse(r.PostForm.Get("tid"))
	form := noteForm{TID: id, Note: strings.TrimSpace(r.PostForm.Get("note")), OpenedWith: r.PostForm.Get("opened_with")}
	checkNote(&form.Validator, form.Note)
	return form, err
}

func (f *noteForm) checkNoNewerNote(saved string) {
	// Why: don't replace a note saved since on another device. If it matches
	// this one, it's a double tap.
	if saved != f.OpenedWith && saved != f.Note {
		f.OpenedWith = saved
		f.AddNonFieldError("Your note has changed since you opened this page. Save again to replace it with this one.")
	}
}

func (s *Server) saveNote(ctx context.Context, page cookPage, form noteForm) error {
	return s.cooks.SaveNote(ctx, cook.Reaction{
		SpaceID: page.Space.ID, TID: form.TID, AuthorID: page.Account.ID, CookTID: page.Cook.TID, Note: form.Note,
	})
}

func (s *Server) noteHandler(w http.ResponseWriter, r *http.Request) {
	page, err := s.newCookPage(r, r.URL.Query().Get("from"), formUnder(navRecipes))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "note.html", notePage{cookPage: page, Form: newNoteForm(page.Reactions.Yours)})
}

func (s *Server) noteFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	form, err := sentNote(r)
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	cookPage, err := s.newCookPage(r, r.PostForm.Get("from"), formUnder(navRecipes))
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	page := notePage{cookPage: cookPage, Form: form}
	if !page.Form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "note.html", page)
		return
	}
	page.Form.checkNoNewerNote(page.Reactions.Yours.Note)
	if !page.Form.Valid() {
		s.render(w, r, http.StatusConflict, "note.html", page)
		return
	}
	if err := s.saveNote(r.Context(), page.cookPage, page.Form); err != nil {
		s.cookError(w, r, err)
		return
	}
	http.Redirect(w, r, page.CookPath(), http.StatusSeeOther)
}

func checkNote(v *validator.Validator, note string) {
	v.CheckField(validator.MaxChars(note, 2000), "note", "Make your note 2,000 characters or fewer.")
}

func (c cookReactions) Notes() []cook.Reaction {
	var notes []cook.Reaction
	if c.Yours.Note != "" {
		notes = append(notes, c.Yours)
	}
	for _, r := range c.Others {
		if r.Note != "" {
			notes = append(notes, r)
		}
	}
	return notes
}

type cookNotes struct{ First, More []cook.Reaction }

func (p cookPage) Notes() cookNotes {
	notes := p.Reactions.Notes()
	// Why: showing four but splitting at three means "more" is never just one.
	if len(notes) <= 4 {
		return cookNotes{First: notes}
	}
	return cookNotes{First: notes[:3], More: notes[3:]}
}
