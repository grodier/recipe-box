package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	sam := bar{Account: account.Account{Name: "Sam"}, Space: space.Space{Name: "Home"}}
	onSettings := sam
	onSettings.Current = "settings"
	s.render(w, r, http.StatusOK, "parts.html", struct {
		Bar, BarOnSettings bar
		Account            account.Account
		LinkError          string
	}{
		Bar:           sam,
		BarOnSettings: onSettings,
		Account:       account.Account{Name: "Sam Cook"},
		LinkError:     "Enter a link starting with http:// or https://",
	})
}
