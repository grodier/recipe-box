package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "parts.html", struct {
		Account   account.Account
		Space     space.Space
		LinkError string
	}{
		Account:   account.Account{Name: "Sam"},
		Space:     space.Space{Name: "Home"},
		LinkError: "Enter a link starting with http:// or https://",
	})
}
