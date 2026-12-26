package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

func keyInAddress(r *http.Request) string {
	return chi.URLParam(r, "key")
}

func spacePath(key string) string {
	return "/spaces/" + key
}

type spaceChoice struct {
	Name, Path string
	Current    bool
}

func newSpaceMenu(address *url.URL, spaces []space.Space, current space.Space) []spaceChoice {
	if len(spaces) == 1 {
		return nil
	}
	query := address.Query()
	query.Del("space")
	choice := url.URL{Path: address.Path, RawQuery: query.Encode()}
	menu := []spaceChoice{{Name: "All spaces", Path: choice.String(), Current: current.Key == ""}}
	for _, sp := range spaces {
		query.Set("space", sp.Key)
		choice.RawQuery = query.Encode()
		menu = append(menu, spaceChoice{Name: sp.Name, Path: choice.String(), Current: sp.Key == current.Key})
	}
	return menu
}

func narrowedRecipesPath(key string) string {
	return "/recipes?space=" + key
}

func cookPath(key string, id tid.TID) string {
	return "/spaces/" + key + "/cooks/" + string(id)
}

func cookPathFrom(key string, id tid.TID, from string) string {
	return withFrom(cookPath(key, id), from)
}

func withFrom(path, from string) string {
	if from == "" {
		return path
	}
	return path + "?from=" + url.QueryEscape(from)
}

func recipePath(key string, id tid.TID) string {
	return "/spaces/" + key + "/recipes/" + string(id)
}

const spaceContextKey = contextKey("space")

func currentSpace(r *http.Request) space.Space {
	sp, _ := r.Context().Value(spaceContextKey).(space.Space)
	return sp
}

func (s *Server) spaceByKey(r *http.Request, key string) (space.Space, error) {
	a, _ := currentAccount(r)
	spaces, err := s.spaces.List(r.Context(), a.ID)
	if err != nil {
		return space.Space{}, err
	}
	return findSpace(spaces, key)
}

func findSpace(spaces []space.Space, key string) (space.Space, error) {
	for _, sp := range spaces {
		if sp.Key == key {
			return sp, nil
		}
	}
	return space.Space{}, space.ErrNotFound
}

func spaceIDs(spaces []space.Space) []string {
	ids := make([]string, len(spaces))
	for i, sp := range spaces {
		ids[i] = sp.ID
	}
	return ids
}

func defaultSpace(spaces []space.Space) space.Space {
	for _, sp := range spaces {
		if sp.Default {
			return sp
		}
	}
	return space.Space{}
}

func (s *Server) loadSpace(key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sp, err := s.spaceByKey(r, key(r))
			if errors.Is(err, space.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				s.serverError(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), spaceContextKey, sp)))
		})
	}
}

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/recipes", http.StatusSeeOther)
}

type spaceForm struct {
	TID     tid.TID
	Name    string
	Default bool
	validator.Validator
}

type newSpacePage struct {
	appPage
	Form spaceForm
}

func (s *Server) newSpaceHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, formUnder(navSettings))
	spaces, err := s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// Why: your first shared space usually becomes where your things go, but
	// a later one shouldn't take over unless you say so.
	onlyPersonal := len(spaces) == 1
	form := spaceForm{TID: tid.New(), Default: onlyPersonal}
	s.render(w, r, http.StatusOK, "new_space.html", newSpacePage{appPage: page, Form: form})
}

func (s *Server) newSpaceFormHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, formUnder(navSettings))
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	form := spaceForm{TID: id, Name: strings.TrimSpace(r.PostForm.Get("name")), Default: r.PostForm.Get("default") == "yes"}
	form.CheckField(validator.NotBlank(form.Name), "name", "Give the space a name.")
	form.CheckField(validator.MaxChars(form.Name, 100), "name", "Make the name 100 characters or fewer.")
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "new_space.html", newSpacePage{appPage: page, Form: form})
		return
	}

	err = s.spaces.CreateShared(r.Context(), page.Account.ID, id, form.Name, form.Default)
	if errors.Is(err, space.ErrDuplicateTID) {
		// Why: the same person saving the same form again, after a double
		// tap or a retry, gets the space they already made.
		_, err := s.spaceByKey(r, string(id))
		if err == nil {
			http.Redirect(w, r, spacePath(string(id)), http.StatusSeeOther)
			return
		}
		if !errors.Is(err, space.ErrNotFound) {
			s.serverError(w, r, err)
			return
		}
		form.TID = tid.New()
		form.AddNonFieldError("That didn't save. Please save again.")
		s.render(w, r, http.StatusConflict, "new_space.html", newSpacePage{appPage: page, Form: form})
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, spacePath(string(id)), http.StatusSeeOther)
}

type spacePage struct {
	appPage
	Members []account.Account
}

func (s *Server) spaceHandler(w http.ResponseWriter, r *http.Request) {
	page := spacePage{appPage: s.newAppPage(r, pageUnder(navSettings))}
	if page.Space.Kind == space.Shared {
		var err error
		page.Members, err = s.spaces.Members(r.Context(), page.Space.ID)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	s.render(w, r, http.StatusOK, "space.html", page)
}

func (s *Server) makeDefaultHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageUnder(navSettings))
	if err := s.spaces.SetDefault(r.Context(), page.Account.ID, page.Space.ID); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, spacePath(page.Space.Key), http.StatusSeeOther)
}
