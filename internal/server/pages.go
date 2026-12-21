package server

import (
	"net/http"
	"strings"
	"unicode"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type appPage struct {
	Account     account.Account
	Space       space.Space
	Path        string
	RecipesPath string
}

func newAppPage(r *http.Request) appPage {
	a, _ := currentAccount(r)
	return appPage{Account: a, Space: currentSpace(r), Path: r.URL.Path, RecipesPath: landingPath(r)}
}

// AriaCurrent is the aria-current value for a link to href: "page" when
// this page is href, "true" when its path is under href, like a recipe
// under Recipes, and empty otherwise.
func (p appPage) AriaCurrent(href string) string {
	switch {
	case p.Path == href:
		return "page"
	case strings.HasPrefix(p.Path, href+"/"):
		return "true"
	default:
		return ""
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
