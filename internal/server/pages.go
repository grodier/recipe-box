package server

import (
	"net/http"
	"net/url"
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
	form  bool
}

func pageAt(l navLink) navPlace    { return navPlace{link: l} }
func pageUnder(l navLink) navPlace { return navPlace{link: l, under: true} }
func formUnder(l navLink) navPlace { return navPlace{link: l, under: true, form: true} }

type appPage struct {
	Account account.Account
	Space   space.Space
	address string
	nav     navPlace
}

func newAppPage(r *http.Request, at navPlace) appPage {
	a, _ := currentAccount(r)
	return appPage{Account: a, Space: currentSpace(r), address: r.URL.RequestURI(), nav: at}
}

// LogCookPath is where the top bar's Log a cook goes. It's empty on a form,
// whose one blue button is Save.
func (p appPage) LogCookPath() string {
	if p.nav.form {
		return ""
	}
	return "/cooks/new?" + url.Values{"from": {p.address}}.Encode()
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
