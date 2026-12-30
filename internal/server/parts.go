package server

import (
	"html/template"
	"net/http"
	"time"

	"github.com/grodier/recipe-box/internal/account"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
)

func (s *Server) partsHandler(w http.ResponseWriter, r *http.Request) {
	sam := account.Account{ID: "sam", Name: "Sam Cook"}
	kitchenReactions := cookReactions{
		Yours: cook.Reaction{AuthorID: sam.ID, AuthorName: "Sam", Stars: 5, Note: "Used thighs, doubled the garlic.\nBest version yet."},
		Others: []cook.Reaction{
			{AuthorName: "Alex", Stars: 1, Note: "Too salty."},
			{AuthorName: "Jo", Note: "Saving mine for tomorrow."},
		},
	}
	clubReactions := cookReactions{Others: []cook.Reaction{
		{AuthorName: "Alex", Stars: 1, Note: "Too salty."},
		{AuthorName: "Jo", Stars: 5, Note: "Added capers. Do that."},
		{AuthorName: "Kim", Stars: 5, Note: "Froze half."},
		{AuthorName: "Lee", Stars: 4, Note: "Needs 10 minutes more in my oven."},
		{AuthorName: "Mo", Stars: 4, Note: "Used breasts and they dried out."},
	}}
	today := time.Date(2026, time.March, 14, 0, 0, 0, 0, time.UTC)
	chicken := calendarCook{Path: "/dev/parts", Title: "Chicken thighs with lemon", SpaceName: "Rodier kitchen", AverageStars: "4.5"}
	noodles := calendarCook{Path: "/dev/parts", Title: "Miso butter noodles", SpaceName: "Personal"}
	cooks := map[string][]calendarCook{
		"2026-03-02": {noodles},
		"2026-03-12": {chicken, noodles},
		"2026-03-14": {noodles, chicken, noodles, chicken},
	}
	january, february := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, time.February, 14, 0, 0, 0, 0, time.UTC)
	spaces := []space.Space{
		{Key: space.PersonalKey, Kind: space.Personal, Name: space.PersonalName},
		{Key: "3jzfcijpj2z2a", Kind: space.Shared, Name: "Rodier kitchen", Default: true},
	}
	menu := newSpaceMenu(r.URL, spaces, space.Space{})
	fields := recipeFields{
		Title:       "Chicken thighs with lemon",
		Link:        "https://www.bonappetit.com/recipe/lemon-chicken",
		Image:       "https://img.example.com/chicken.svg",
		Description: "Crisp-skinned thighs, roasted over lemon slices that turn into the sauce.",
		Ingredients: "8 chicken thighs, bone in\n2 lemons, sliced\n250 ml chicken stock",
		Steps:       "Heat the oven to 220°C.\nRoast the thighs over the lemons for 40 minutes.",
	}
	fields.TheirVersion = recipe.Recipe{
		TID: "3jzfcijpj2z2a", ChangedByName: "Alex",
		Title: "Chicken thighs with olives", Link: fields.Link, Image: fields.Image, Description: fields.Description,
		Ingredients: []string{"8 chicken thighs, bone in", "100 g green olives", "250 ml chicken stock"}, Steps: recipe.TidySteps(fields.Steps),
	}
	s.render(w, r, http.StatusOK, "parts.html", struct {
		RecipesPage, SettingsPage                    appPage
		Spaces                                       []space.Space
		SpaceMenu                                    []spaceChoice
		LinkError                                    string
		CookForm                                     cookForm
		CookPage, ClubCookPage                       cookPage
		RecipeCooks                                  []recipeCook
		MonthPage, WeekPage, YearPage, FutureDayPage calendarPage
		Photos                                       []template.URL
	}{
		RecipesPage:  appPage{Account: sam, nav: pageAt(navRecipes)},
		SettingsPage: appPage{Account: sam, nav: pageAt(navSettings)},
		Spaces:       spaces,
		SpaceMenu:    menu,
		LinkError:    "That isn't a web address. Paste the link to the recipe.",
		CookForm: cookForm{
			recipeFields: fields,
			Date:         "2026-12-14", Stars: 4,
		},
		CookPage: cookPage{
			appPage:   appPage{Account: sam},
			Reactions: kitchenReactions,
		},
		ClubCookPage: cookPage{
			appPage:   appPage{Account: sam},
			Reactions: clubReactions,
		},
		RecipeCooks: []recipeCook{
			{Path: "/dev/parts", Date: "12 March", Reactions: kitchenReactions},
			{Path: "/dev/parts", Date: "2 March", Reactions: clubReactions},
			{Path: "/dev/parts", Date: "24 February", Reactions: cookReactions{Yours: cook.Reaction{AuthorID: sam.ID, Stars: 4, Note: "Used breasts, and they dried out before the skin crisped. Thighs next time, skin side down for the first 20 minutes, then turn. Half the stock, twice the lemon, and salt only at the end because the olives bring plenty."}}},
			{Path: "/dev/parts", Date: "12 January"},
		},
		MonthPage: calendarPage{appPage: appPage{Address: "/dev/parts"}, SpaceMenu: menu, Month: newCalendarMonth(today.AddDate(0, 0, -2), today, cooks)},
		WeekPage:  calendarPage{appPage: appPage{Address: "/dev/parts"}, SpaceMenu: menu, View: "week", Month: newCalendarMonth(today, today, cooks)},
		YearPage: calendarPage{
			Month: newCalendarMonth(february, today, nil),
			Year:  newCalendarYear(january, february, today, []cook.Cook{{Date: february}, {Date: today}, {Date: today}}),
		},
		FutureDayPage: calendarPage{Month: newCalendarMonth(today.AddDate(0, 0, 1), today, nil)},
		// Why: drawn inline, so no sample image ships with the app.
		Photos: []template.URL{
			"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 400 300'%3E%3Crect width='400' height='300' fill='%23c8553d'/%3E%3Ccircle cx='200' cy='150' r='110' fill='%23f2d0a4'/%3E%3Ccircle cx='200' cy='150' r='85' fill='none' stroke='%23c8553d' stroke-opacity='.25' stroke-width='3'/%3E%3Ccircle cx='167' cy='182' r='20' fill='%23588b8b' opacity='.85'/%3E%3Ccircle cx='182' cy='125' r='33' fill='%23588b8b' opacity='.85'/%3E%3Ccircle cx='247' cy='167' r='33' fill='%23588b8b' opacity='.85'/%3E%3Ccircle cx='233' cy='158' r='24' fill='%23588b8b' opacity='.85'/%3E%3Ccircle cx='162' cy='172' r='18' fill='%23588b8b' opacity='.85'/%3E%3C/svg%3E",
			"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 400 300'%3E%3Crect width='400' height='300' fill='%239c6644'/%3E%3Ccircle cx='200' cy='150' r='110' fill='%23ede0d4'/%3E%3Ccircle cx='200' cy='150' r='85' fill='none' stroke='%239c6644' stroke-opacity='.25' stroke-width='3'/%3E%3Ccircle cx='229' cy='142' r='29' fill='%237f5539' opacity='.85'/%3E%3Ccircle cx='238' cy='177' r='18' fill='%237f5539' opacity='.85'/%3E%3Ccircle cx='209' cy='141' r='38' fill='%237f5539' opacity='.85'/%3E%3Ccircle cx='156' cy='130' r='21' fill='%237f5539' opacity='.85'/%3E%3Ccircle cx='197' cy='170' r='25' fill='%237f5539' opacity='.85'/%3E%3C/svg%3E",
			"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 400 300'%3E%3Crect width='400' height='300' fill='%23e07a5f'/%3E%3Ccircle cx='200' cy='150' r='110' fill='%23f4f1de'/%3E%3Ccircle cx='200' cy='150' r='85' fill='none' stroke='%23e07a5f' stroke-opacity='.25' stroke-width='3'/%3E%3Ccircle cx='223' cy='120' r='33' fill='%233d405b' opacity='.85'/%3E%3Ccircle cx='247' cy='143' r='19' fill='%233d405b' opacity='.85'/%3E%3Ccircle cx='150' cy='128' r='39' fill='%233d405b' opacity='.85'/%3E%3Ccircle cx='225' cy='170' r='29' fill='%233d405b' opacity='.85'/%3E%3Ccircle cx='190' cy='112' r='26' fill='%233d405b' opacity='.85'/%3E%3C/svg%3E",
		},
	})
}
