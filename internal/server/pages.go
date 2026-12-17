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
	// SpaceKey is the space as the address names it, such as "self", for
	// links to its pages.
	SpaceKey string
	Section  string
}

func (s *Server) newLoggedInPage(r *http.Request, spaceKey, section string) (loggedInPage, error) {
	a, _ := currentAccount(r)
	sp, err := s.spaceByKey(r, spaceKey)
	if err != nil {
		return loggedInPage{}, err
	}
	return loggedInPage{Account: a, Space: sp, SpaceKey: spaceKey, Section: section}, nil
}

func avatarLetter(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return ""
}
