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
	// Why: a page under a tab, like a recipe under Recipes, marks the tab
	// "true", not "page".
	Under       bool
	RecipesPath string
}

func newAppPage(r *http.Request, section string) appPage {
	a, _ := currentAccount(r)
	return appPage{Account: a, Space: currentSpace(r), Section: section, RecipesPath: landingPath(r)}
}

func (p appPage) Current(section string) string {
	switch {
	case p.Section != section:
		return ""
	case p.Under:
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
