package server

import (
	"net/http"
	"unicode"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

type navLink string

const (
	navRecipes  navLink = "recipes"
	navCalendar navLink = "calendar"
	navDiscover navLink = "discover"
	navSettings navLink = "settings"
)

type navPlace struct {
	link  navLink
	under bool
}

func pageAt(l navLink) navPlace    { return navPlace{link: l} }
func pageUnder(l navLink) navPlace { return navPlace{link: l, under: true} }

type appPage struct {
	Account     account.Account
	Space       space.Space
	RecipesPath string
	nav         navPlace
}

func newAppPage(r *http.Request, at navPlace) appPage {
	a, _ := currentAccount(r)
	return appPage{Account: a, Space: currentSpace(r), RecipesPath: landingPath(r), nav: at}
}

// AriaCurrent is the aria-current value for the bar link l: "page" on l's
// own page, "true" on a page under it, like a recipe under Recipes, and
// empty otherwise. Templates pass l as a plain string, so a misspelt link marks nothing.
func (p appPage) AriaCurrent(l navLink) string {
	switch {
	case p.nav.link != l:
		return ""
	case p.nav.under:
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
