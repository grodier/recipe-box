package server

import (
	"net/http"
	"unicode"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type loggedInPage struct {
	Account account.Account
	Space   space.Space
	Section string
}

func (s *Server) newLoggedInPage(r *http.Request, section string) (loggedInPage, error) {
	a, _ := currentAccount(r)
	sp, err := s.spaces.Personal(r.Context(), a.ID)
	if err != nil {
		return loggedInPage{}, err
	}
	return loggedInPage{Account: a, Space: sp, Section: section}, nil
}

func avatarLetter(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return ""
}
