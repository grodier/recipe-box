package server

import (
	"net/http"
	"time"
	"unicode"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/space"
)

const sessionSavedCookPath = "savedCookPath"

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
	Account       account.Account
	Space         space.Space
	Address       string
	SavedCookPath string
	nav           navPlace
}

func (s *Server) newAppPage(r *http.Request, at navPlace) appPage {
	a, _ := currentAccount(r)
	return appPage{
		Account:       a,
		Space:         currentSpace(r),
		Address:       r.URL.RequestURI(),
		SavedCookPath: s.sessions.PopString(r.Context(), sessionSavedCookPath),
		nav:           at,
	}
}

func (p appPage) IsForm() bool { return p.nav.form }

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

func (s *Server) today(r *http.Request) time.Time {
	return s.dateIn(readersTimeZone(r, time.UTC))
}

// Why: a reader whose time zone we don't know could be in the first one to
// reach each day, UTC+14, and must still be able to log today.
func (s *Server) latestCookDate(r *http.Request) time.Time {
	return s.dateIn(readersTimeZone(r, time.FixedZone("UTC+14", 14*60*60)))
}

func (s *Server) dateIn(loc *time.Location) time.Time {
	now := s.now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// Why: the server can't see the reader's time zone, so a script on every page
// saves it in this cookie.
func readersTimeZone(r *http.Request, fallback *time.Location) *time.Location {
	if c, err := r.Cookie("timezone"); err == nil {
		if loc, err := time.LoadLocation(c.Value); err == nil {
			return loc
		}
	}
	return fallback
}

func avatarLetter(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return ""
}
