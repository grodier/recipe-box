package server

import (
	"errors"
	"net/http"
)

type errorPage struct {
	appPage
	Title, Message string
	OfferLogIn     bool
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, status int, page errorPage) {
	// Why: not newAppPage, which shows "Cook saved" only once: a browser asking
	// for an icon that isn't there would use it up.
	a, _ := currentAccount(r)
	page.appPage = appPage{Account: a, Address: "/recipes"}
	w.Header().Set("Cache-Control", "no-store")
	if err := s.tryRender(w, status, "error.html", page); err != nil {
		s.logger.Error(err.Error(), "method", r.Method, "uri", r.URL.RequestURI())
		http.Error(w, page.Title, status)
	}
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	_, loggedIn := currentAccount(r)
	s.renderError(w, r, http.StatusNotFound, errorPage{
		Title:      "Page not found",
		Message:    "The link may be wrong, or the page may have been deleted.",
		OfferLogIn: !loggedIn,
	})
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.logger.Error(err.Error(), "method", r.Method, "uri", r.URL.RequestURI())
	s.renderError(w, r, http.StatusInternalServerError, errorPage{
		Title:   "Something went wrong",
		Message: "The problem is in Recipe box, not something you did. Try again in a few minutes.",
	})
}

func (s *Server) formError(w http.ResponseWriter, r *http.Request, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		s.renderError(w, r, http.StatusRequestEntityTooLarge, errorPage{
			Title:   "That form was too large",
			Message: "Nothing was saved. Go back and try again with less text.",
		})
		return
	}
	s.unreadableForm(w, r)
}

func (s *Server) unreadableForm(w http.ResponseWriter, r *http.Request) {
	s.renderError(w, r, http.StatusBadRequest, errorPage{
		Title:   "That form couldn't be read",
		Message: "Nothing was saved. Go back and try again.",
	})
}

func (s *Server) crossOriginDenied(w http.ResponseWriter, r *http.Request) {
	s.renderError(w, r, http.StatusForbidden, errorPage{
		Title:   "That form was refused",
		Message: "It was sent from another site, so nothing was saved.",
	})
}
