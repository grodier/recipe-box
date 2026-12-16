package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type partsPage struct {
	OnSpace, OnSettings loggedInPage
	Account             account.Account
	LinkError           string
}

var sampleAccount = account.Account{Name: "Sam"}

var parts = partsPage{
	OnSpace:    loggedInPage{Account: sampleAccount, Space: space.Space{Name: "Home"}},
	OnSettings: loggedInPage{Account: sampleAccount, Space: space.Space{Name: "Home"}, CurrentLink: settingsLink},
	Account:    sampleAccount,
	LinkError:  "Enter a link starting with http:// or https://",
}

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "parts.html", parts)
}
