package server

import (
	"net/http"
	"unicode"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type appPage struct {
	Account     account.Account
	Space       space.Space
	Section     string
	UnderTab    bool
	RecipesPath string
}

func newAppPage(r *http.Request, section string) appPage {
	a, _ := currentAccount(r)
	return appPage{Account: a, Space: currentSpace(r), Section: section, RecipesPath: landingPath(r)}
}

// Current is the aria-current value for a link to section: "page" on its
// own page, "true" on a page under it, like a recipe under Recipes, and
// empty elsewhere.
func (p appPage) Current(section string) string {
	switch {
	case p.Section != section:
		return ""
	case p.UnderTab:
		return "true"
	default:
		return "page"
	}
}

func avatarLetter(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return ""
}
