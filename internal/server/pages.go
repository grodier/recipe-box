package server

import (
	"net/http"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

// Why: the top bar and the page body both read these, so a page's own data
// embeds this rather than nesting it under the bar.
type loggedInPage struct {
	Account     account.Account
	Space       space.Space
	CurrentLink string
}

const settingsLink = "settings"

func (s *Server) newLoggedInPage(r *http.Request, currentLink string) (loggedInPage, error) {
	a, _ := currentAccount(r)
	sp, err := s.spaces.Personal(r.Context(), a.ID)
	if err != nil {
		return loggedInPage{}, err
	}
	return loggedInPage{Account: a, Space: sp, CurrentLink: currentLink}, nil
}
