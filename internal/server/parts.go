package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type partsPage struct {
	SpacePage, SettingsPage loggedInPage
	LinkError               string
}

var (
	sampleAccount = account.Account{Name: "Sam Cook"}
	sampleSpace   = space.Space{Name: "Home"}
)

var parts = partsPage{
	SpacePage:    loggedInPage{Account: sampleAccount, Space: sampleSpace},
	SettingsPage: loggedInPage{Account: sampleAccount, Space: sampleSpace, CurrentLink: settingsLink},
	LinkError:    "Enter a link starting with http:// or https://",
}

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "parts.html", parts)
}
