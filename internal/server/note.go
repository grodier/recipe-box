package server

import (
	"errors"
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

func (s *Server) noteHandler(w http.ResponseWriter, r *http.Request) {
	var page notePage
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
	yours := page.YourReaction()
	page.Form = noteForm{TID: yours.TID, Note: yours.Note, OpenedWith: yours.Note}
	if yours.TID == "" {
		page.Form.TID = tid.New()
	}
	s.render(w, r, http.StatusOK, "note.html", page)
}

func (s *Server) noteFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	var page notePage
	page.cookPage, err = s.newCookPage(r, formUnder(navRecipes))
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Form = noteForm{TID: id, Note: strings.TrimSpace(r.PostForm.Get("note")), OpenedWith: r.PostForm.Get("opened_with")}
	form := &page.Form
	checkNote(&form.Validator, form.Note)
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "note.html", page)
		return
	}
	// Why: a note saved on another device since would be replaced unseen. When
	// it's the same as this one, it's a double tap, already saved.
	if saved := page.YourReaction().Note; !sameText(saved, form.OpenedWith) && !sameText(saved, form.Note) {
		form.OpenedWith = saved
		form.AddNonFieldError("Your note has changed since you opened this page. Save again to replace it with this one.")
		s.render(w, r, http.StatusConflict, "note.html", page)
		return
	}

	err = s.cooks.SaveNote(r.Context(), cook.Reaction{
		SpaceID: page.Space.ID, TID: id, AuthorID: page.Account.ID, CookTID: page.Cook.TID, Note: form.Note,
	})
	if errors.Is(err, cook.ErrNotYourReaction) {
		http.Error(w, "You can only change your own note.", http.StatusForbidden)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, cookPath(page.Space.Key, page.Cook.TID), http.StatusSeeOther)
}

// Why: browsers send every line break as \r\n, however it was saved.
func sameText(a, b string) bool {
	return strings.ReplaceAll(a, "\r\n", "\n") == strings.ReplaceAll(b, "\r\n", "\n")
}

func checkNote(v *validator.Validator, note string) {
	v.CheckField(validator.MaxChars(note, 2000), "note", "Make your note 2,000 characters or fewer.")
}

type cookNotes struct{ First, More []cook.Reaction }

func (p cookPage) Notes() cookNotes {
	var notes []cook.Reaction
	if yours := p.YourReaction(); yours.Note != "" {
		notes = append(notes, yours)
	}
	for _, r := range p.Reactions {
		if r.Note != "" && r.AuthorID != p.Account.ID {
			notes = append(notes, r)
		}
	}
	// Why: showing four but splitting at three means "more" is never just one.
	if len(notes) <= 4 {
		return cookNotes{First: notes}
	}
	return cookNotes{First: notes[:3], More: notes[3:]}
}
