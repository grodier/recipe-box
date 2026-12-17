package server

import (
	"net/http"
	"unicode"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type appPage struct {
	Account account.Account
	Space   space.Space
	Section string
}

// Why: only for pages under /spaces/{key}, where loadSpace has already
// resolved the space.
func newAppPage(r *http.Request, section string) appPage {
	a, _ := currentAccount(r)
	return appPage{Account: a, Space: currentSpace(r), Section: section}
}

func avatarLetter(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return ""
}
