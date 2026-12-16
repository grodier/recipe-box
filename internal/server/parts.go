package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	sam := account.Account{Name: "Sam Cook"}
	home := space.Space{Name: "Home"}
	s.render(w, r, http.StatusOK, "parts.html", struct {
		SpacePage, SettingsPage loggedInPage
		LinkError               string
	}{
		SpacePage:    loggedInPage{Account: sam, Space: home},
		SettingsPage: loggedInPage{Account: sam, Space: home, Section: "settings"},
		LinkError:    "Enter a link starting with http:// or https://",
	})
}
