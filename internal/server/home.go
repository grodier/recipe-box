package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
)

func (s *Server) homeHandler(w http.ResponseWriter, r *http.Request) {
	a, _ := currentAccount(r)
	s.render(w, r, http.StatusOK, "home.html", struct{ Account account.Account }{a})
}
