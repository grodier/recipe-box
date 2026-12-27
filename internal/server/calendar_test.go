package server

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

func calendarWeeks(t *testing.T, p page) [][]*xhtml.Node {
	t.Helper()
	var weeks [][]*xhtml.Node
	for _, row := range findAll(find(p.doc(t), tag("tbody")), tag("tr")) {
		weeks = append(weeks, findAll(row, tag("a")))
	}
	return weeks
}

func calendarDayLink(t *testing.T, p page, date string) *xhtml.Node {
	t.Helper()
	day := find(find(p.doc(t), tag("table")), linkTo("/calendar?day="+date))
	if day == nil {
		t.Fatalf("the month has no link to %s:\n%s", date, p.body)
	}
	return day
}

func listedOn(t *testing.T, p page, heading string) (rows, links []string) {
	t.Helper()
	list := listAfter(t, p, heading)
	if list == nil {
		t.Fatalf("the calendar doesn't list the cooks of %s:\n%s", heading, p.body)
	}
	for _, li := range findAll(list, tag("li")) {
		rows = append(rows, screenReaderText(li))
		if a := find(li, tag("a")); a != nil {
			links = append(links, attr(a, "href"))
		}
	}
	return rows, links
}

func mainLink(t *testing.T, p page, name string) string {
	t.Helper()
	link := find(find(p.doc(t), tag("main")), func(n *xhtml.Node) bool {
		return n.Data == "a" && (attr(n, "aria-label") == name || screenReaderText(n) == name)
	})
	if link == nil {
		t.Fatalf("the page has no link named %q:\n%s", name, p.body)
	}
	return attr(link, "href")
}

func TestCalendarShowsTheCooksOfEverySpaceYouAreInAndNoOthers(t *testing.T) {
	george, alex, kitchen := georgeAndAlex(t)
	outsider := signedUp(t, "Sam")
	on := func(date, stars string) url.Values { return url.Values{"date": {date}, "stars": {stars}} }

	soup := alex.logCook(t, alex.postRecipe(t, kitchen, "Soup", ""), on("2026-12-14", "4"))
	george.tapStar(t, soup, 5)
	sameTID := with(on("2026-12-14", "0"), url.Values{"tid": {strings.TrimPrefix(soup, "/spaces/"+kitchen+"/cooks/")}})
	dal := george.logCook(t, george.postRecipe(t, "self", "Dal", ""), sameTID)
	george.logCook(t, george.postRecipe(t, "self", "Noodles", ""), on("2026-11-30", "3"))
	alex.logCook(t, alex.postRecipe(t, "self", "Alex's secret", ""), on("2026-12-14", "1"))
	outsider.logCook(t, outsider.postRecipe(t, "self", "Sam's secret", ""), on("2026-12-14", "1"))

	p := george.get("/calendar?day=2026-12-14")
	rows, links := listedOn(t, p, "Monday 14 December")
	if want := []string{"Soup Rodier kitchen 4.5 stars", "Dal Personal", "Log a cook on this day"}; !slices.Equal(rows, want) {
		t.Errorf("14 December lists %q, want, in the order logged, %q", rows, want)
	}
	from := "?from=%2Fcalendar%3Fday%3D2026-12-14"
	if want := []string{soup + from, dal + from}; len(links) != 3 || !slices.Equal(links[:2], want) {
		t.Errorf("14 December links to %q, want %q and the link to log", links, want)
	}
	var cooked []string
	for _, week := range calendarWeeks(t, p) {
		for _, day := range week {
			if label := attr(day, "aria-label"); !strings.Contains(label, ", 0 cooks") {
				cooked = append(cooked, label)
			}
		}
	}
	if want := []string{"Monday 30 November, 1 cook", "Monday 14 December, 2 cooks, selected"}; !slices.Equal(cooked, want) {
		t.Errorf("the days with cooks are %q, want %q", cooked, want)
	}
	if strings.Contains(p.body, "secret") {
		t.Errorf("George sees a cook from a space George isn't in:\n%s", p.body)
	}

	alone := outsider.get("/calendar?day=2026-12-14")
	if rows, _ := listedOn(t, alone, "Monday 14 December"); !slices.Equal(rows, []string{"Sam's secret 1 star", "Log a cook on this day"}) {
		t.Errorf("someone only in Personal sees %q, want their own cook with no space", rows)
	}
}

func TestCalendarMonthsAreWholeWeeksAndTheArrowsOpenTheFirstOrToday(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	for _, tt := range []struct {
		day, name, previous, next string
		weeks                     int
		first, last               string
	}{
		{"2026-12-14", "December 2026", "2026-11-01", "2027-01-01", 5, "2026-11-30", "2027-01-03"},
		{"2027-01-31", "January 2027", "2026-12-23", "2027-02-01", 5, "2026-12-28", "2027-01-31"},
		{"2026-11-30", "November 2026", "2026-10-01", "2026-12-23", 6, "2026-10-26", "2026-12-06"},
		{"2027-02-10", "February 2027", "2027-01-01", "2027-03-01", 4, "2027-02-01", "2027-02-28"},
		{"2025-12-31", "December 2025", "2025-11-01", "2026-01-01", 5, "2025-12-01", "2026-01-04"},
	} {
		p := b.get("/calendar?day=" + tt.day)
		if got := screenReaderText(find(p.doc(t), tag("h1"))); got != tt.name {
			t.Errorf("%s opens %q, want %q", tt.day, got, tt.name)
		}
		if got, want := mainLink(t, p, "Previous month"), "/calendar?day="+tt.previous; got != want {
			t.Errorf("from %s, the previous month is %q, want %q", tt.day, got, want)
		}
		if got, want := mainLink(t, p, "Next month"), "/calendar?day="+tt.next; got != want {
			t.Errorf("from %s, the next month is %q, want %q", tt.day, got, want)
		}
		if got := mainLink(t, p, "Today"); got != "/calendar" {
			t.Errorf("from %s, Today goes to %q", tt.day, got)
		}

		weeks := calendarWeeks(t, p)
		if len(weeks) != tt.weeks {
			t.Errorf("%s has %d weeks, want %d", tt.name, len(weeks), tt.weeks)
		}
		for _, week := range weeks {
			if len(week) != 7 || !strings.HasPrefix(attr(week[0], "aria-label"), "Monday ") {
				t.Errorf("%s has a week of %d days starting on %q, want 7 from Monday", tt.name, len(week), attr(week[0], "aria-label"))
			}
		}
		lastWeek := weeks[len(weeks)-1]
		first, last := attr(weeks[0][0], "href"), attr(lastWeek[len(lastWeek)-1], "href")
		if first != "/calendar?day="+tt.first || last != "/calendar?day="+tt.last {
			t.Errorf("%s runs from %q to %q, want %s to %s", tt.name, first, last, tt.first, tt.last)
		}
	}
}

func TestCalendarOpensOnToday(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	for _, address := range []string{"/calendar", "/calendar?day=someday", "/calendar?day=2026-02-30", "/calendar?day="} {
		p := b.get(address)
		if rows, _ := listedOn(t, p, "Wednesday 23 December"); !slices.Equal(rows, []string{"Nothing logged.", "Log a cook on this day"}) {
			t.Errorf("%s lists %q, want today, with nothing logged", address, rows)
		}
		today := calendarDayLink(t, p, "2026-12-23")
		if got, want := attr(today, "aria-label"), "Wednesday 23 December, 0 cooks, selected"; got != want {
			t.Errorf("%s calls today %q, want %q", address, got, want)
		}
		if got := attr(today, "aria-current"); got != "date" {
			t.Errorf("%s gives today aria-current=%q, want date", address, got)
		}
	}
	newBrowser(t, "").get("/calendar").wantAt(t, "/login")
}

func TestTheCalendarsSwitchMarksTheViewOnScreen(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	for address, want := range map[string][]string{
		"/calendar":                     {"Month page"},
		"/calendar?view=week":           {"Week page"},
		"/calendar?year=2026":           nil,
		"/calendar?view=week&year=2026": nil,
	} {
		var marked []string
		for _, a := range findAll(find(b.get(address).doc(t), tag("main")), tag("a")) {
			name := screenReaderText(a)
			if slices.Contains([]string{"Month", "Week"}, name) && has(a, "aria-current") {
				marked = append(marked, name+" "+attr(a, "aria-current"))
			}
		}
		if !slices.Equal(marked, want) {
			t.Errorf("%s marks %q, want %q", address, marked, want)
		}
	}
}

func TestCalendarFutureDaysCannotBeLogged(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	if rows, links := listedOn(t, b.get("/calendar?day=2026-12-25"), "Friday 25 December"); !slices.Equal(rows, []string{"You can log this day once it's cooked."}) || links != nil {
		t.Errorf("an empty future day lists %q with links %q", rows, links)
	}

	cook := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2026-12-24"}})
	if rows, links := listedOn(t, b.get("/calendar?day=2026-12-24"), "Thursday 24 December"); !slices.Equal(rows, []string{"Dal"}) || !slices.Equal(links, []string{cook + "?from=%2Fcalendar%3Fday%3D2026-12-24"}) {
		t.Errorf("a future day with a cook, logged where it's already the 24th, lists %q with links %q, want only the cook", rows, links)
	}
}

func TestCalendarDaysShowAsManyCooksAsFit(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	recipe := b.postRecipe(t, "self", "Dal", "")
	for _, want := range []string{"14 Dal", "14 Dal Dal", "14 Dal Dal Dal", "14 +1 Dal Dal +2 more", "14 +2 Dal Dal +3 more"} {
		b.logCook(t, recipe, url.Values{"date": {"2026-12-14"}})
		if got := screenReaderText(calendarDayLink(t, b.get("/calendar"), "2026-12-14")); got != want {
			t.Errorf("the day shows %q, want %q", got, want)
		}
	}
}

func TestLogACookOnACalendarDayStartsOnItAndReturnsToIt(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	form := b.get(mainLink(t, b.get("/calendar?day=2026-12-14"), "Log a cook on this day"))
	form.wantAt(t, "/cooks/new")
	if got := form.formValue(t, "date"); got != "2026-12-14" {
		t.Errorf("the form starts on %q, want the 14th", got)
	}
	if _, to := b.unfollowed(http.MethodPost, "/cooks/new", with(form.filled(t), url.Values{"title": {"Dal"}})); to != "/calendar?day=2026-12-14" {
		t.Errorf("Save goes to %q, want the 14th", to)
	}
}

func listedInWeek(t *testing.T, p page, week string) (days []string) {
	t.Helper()
	list := listAfter(t, p, week)
	if list == nil {
		t.Fatalf("%s doesn't list the week %s:\n%s", p.path, week, p.body)
	}
	for day := range list.ChildNodes() {
		if day.Type == xhtml.ElementNode {
			days = append(days, screenReaderText(day))
		}
	}
	return days
}

func TestCalendarWeekListsEachDaysCooksAndTheArrowsKeepTheWeekday(t *testing.T) {
	george, alex, kitchen := georgeAndAlex(t)
	on := func(date, stars string) url.Values { return url.Values{"date": {date}, "stars": {stars}} }
	soup := alex.logCook(t, alex.postRecipe(t, kitchen, "Soup", ""), on("2026-12-14", "4"))
	george.tapStar(t, soup, 5)
	george.logCook(t, george.postRecipe(t, "self", "Dal", ""), on("2026-12-14", "0"))
	george.logCook(t, george.postRecipe(t, "self", "Noodles", ""), on("2026-12-20", "3"))
	george.logCook(t, george.postRecipe(t, "self", "Pancakes", ""), on("2026-12-21", "0"))

	want := []string{
		"Mon 14 Soup Rodier kitchen 4.5 stars Dal Personal Log another cook", "Tue 15 Nothing logged. Log", "Wed 16 Nothing logged. Log", "Thu 17 Nothing logged. Log",
		"Fri 18 Nothing logged. Log", "Sat 19 Nothing logged. Log", "Sun 20 Noodles Personal 3 stars Log another cook",
	}
	p := george.get("/calendar?day=2026-12-16&view=week")
	if got := listedInWeek(t, p, "14–20 December"); !slices.Equal(got, want) {
		t.Errorf("the week lists %q, want %q", got, want)
	}
	if got := screenReaderText(find(p.doc(t), tag("h1"))); got != "14–20 December" {
		t.Errorf("the week's heading is %q, want 14–20 December", got)
	}
	for name, want := range map[string]string{
		"Previous week":  "/calendar?day=2026-12-09&view=week",
		"Next week":      "/calendar?day=2026-12-23&view=week",
		"Previous month": "/calendar?day=2026-11-01&view=week",
		"Next month":     "/calendar?day=2027-01-01&view=week",
		"Today":          "/calendar?view=week",
		"Month":          "/calendar?day=2026-12-16",
		"Week":           "/calendar?day=2026-12-16&view=week",
		"Wednesday 16 December, 0 cooks, selected": "/calendar?day=2026-12-16&view=week",
		"Sunday 20 December, 1 cook":               "/calendar?day=2026-12-20&view=week",
		"Tuesday 1 December, 0 cooks":              "/calendar?day=2026-12-01&view=week",
	} {
		link := find(find(p.doc(t), tag("main")), func(n *xhtml.Node) bool {
			return linkTo(want)(n) && (attr(n, "aria-label") == name || screenReaderText(n) == name)
		})
		if link == nil {
			t.Errorf("the week has no link named %q to %s:\n%s", name, want, p.body)
		}
	}

	month := george.get("/calendar?day=2026-12-16")
	if got := listedInWeek(t, month, "14–20 December"); !slices.Equal(got, want) {
		t.Errorf("beside the month, the week lists %q, want %q", got, want)
	}
	if got := mainLink(t, month, "Week"); got != "/calendar?day=2026-12-16&view=week" {
		t.Errorf("the month's switch goes to %q, want the selected day's week", got)
	}
}

func TestCalendarWeekAcrossTwoMonthsNamesBoth(t *testing.T) {
	b := signedUpAt(t, "2027-01-10T12:00:00Z")
	b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2027-01-03"}})
	want := []string{
		"Mon 28 Nothing logged. Log", "Tue 29 Nothing logged. Log", "Wed 30 Nothing logged. Log", "Thu 31 Nothing logged. Log",
		"Fri 1 Nothing logged. Log", "Sat 2 Nothing logged. Log", "Sun 3 Dal Log another cook",
	}
	for _, day := range []string{"2026-12-31", "2027-01-01"} {
		p := b.get("/calendar?view=week&day=" + day)
		if got := listedInWeek(t, p, "28 Dec – 3 Jan"); !slices.Equal(got, want) {
			t.Errorf("%s's week lists %q, want %q", day, got, want)
		}
	}
}

func TestCalendarWeekLogsACookOnAnyDayButAFutureOne(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	recipe := b.postRecipe(t, "self", "Dal", "")
	for _, date := range []string{"2026-12-21", "2026-12-24"} {
		b.logCook(t, recipe, url.Values{"date": {date}})
	}
	const calendar = "/calendar?day=2026-12-21&view=week"
	week := b.get(calendar)
	var labels []string
	for _, a := range findAll(find(week.doc(t), tag("main")), tag("a")) {
		if label := attr(a, "aria-label"); strings.HasPrefix(label, "Log ") {
			labels = append(labels, label)
		}
	}
	if want := []string{"Log another cook on Monday 21 December", "Log a cook on Tuesday 22 December", "Log a cook on Wednesday 23 December"}; !slices.Equal(labels, want) {
		t.Fatalf("the week offers %q, want %q", labels, want)
	}

	for name, date := range map[string]string{labels[0]: "2026-12-21", labels[1]: "2026-12-22"} {
		form := b.get(mainLink(t, week, name))
		if got := form.formValue(t, "date"); got != date {
			t.Errorf("%s starts on %q, want %s", name, got, date)
		}
		if got := cancelLink(t, form); got != calendar {
			t.Errorf("Cancel from %s goes to %q, want the week", name, got)
		}
		if _, to := b.unfollowed(http.MethodPost, "/cooks/new", with(form.filled(t), url.Values{"title": {"Soup"}})); to != "/calendar?day="+date+"&view=week" {
			t.Errorf("Save from %s goes to %q, want that day in its week", name, to)
		}
	}
}

func (p page) wantBackToDay(t *testing.T, day, calendar string) {
	t.Helper()
	p.wantBars(t, "Calendar", "true", "")
	if href, text := backLink(t, p); href != calendar || text != day {
		t.Errorf("%s: the back link is %q to %q, want %q to %q", p.path, text, href, day, calendar)
	}
}

func TestACookOpenedFromTheCalendarGoesBackToItsDay(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	kitchen := b.saveSpace(t, b.get("/spaces/new"), "Rodier kitchen", false)
	dal := b.postRecipe(t, kitchen, "Dal", "")
	path := b.logCook(t, dal, url.Values{"date": {"2026-12-14"}})
	const day = "14 December"

	for _, calendar := range []string{
		"/calendar?day=2026-12-14",
		"/calendar?day=2026-12-14&space=" + kitchen + "&view=week",
	} {
		opened := attr(find(b.get(calendar).doc(t), func(n *xhtml.Node) bool { return strings.HasPrefix(attr(n, "href"), path+"?") }), "href")
		p := b.get(opened)
		p.wantAt(t, path)
		p.wantBackToDay(t, day, calendar)
		if link := find(find(p.doc(t), tag("h1")), tag("a")); link != nil {
			t.Errorf("the date links to %q as well as the back link", attr(link, "href"))
		}
		if got := mainLink(t, p, "Dal"); got != dal {
			t.Errorf("the recipe's name links to %q, want the recipe %q", got, dal)
		}

		b.tapStar(t, opened, 4).wantBackToDay(t, day, calendar)

		for _, tt := range []struct{ link, note string }{{"Add a note", "Too salty."}, {"Edit cook", ""}} {
			form := b.get(mainLink(t, b.get(opened), tt.link))
			form.wantBars(t, "Calendar", "true", "")
			back, _ := backLink(t, form)
			for _, leave := range []string{back, cancelLink(t, form)} {
				b.get(leave).wantBackToDay(t, day, calendar)
			}
			refused := b.post(form.path, with(form.filled(t), url.Values{"note": {strings.Repeat("a", 2001)}}))
			if refused.status != http.StatusUnprocessableEntity {
				t.Fatalf("a note that is too long gets %d, want 422", refused.status)
			}
			refused.wantBars(t, "Calendar", "true", "")
			saved := b.post(form.path, with(refused.filled(t), url.Values{"note": {tt.note}}))
			saved.wantAt(t, path)
			saved.wantBackToDay(t, day, calendar)
		}
	}
}

func TestACooksWayBackIsItsOwnDayAndNeverOffTheSite(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	kitchen := b.saveSpace(t, b.get("/spaces/new"), "Rodier kitchen", false)
	dal := b.postRecipe(t, "self", "Dal", "")
	path := b.logCook(t, dal, url.Values{"date": {"2025-12-14"}})
	open := func(from string) page { return b.get(path + "?" + url.Values{"from": {from}}.Encode()) }

	for from, calendar := range map[string]string{
		"/calendar":                          "/calendar?day=2025-12-14",
		"/calendar?day=2026-12-01&view=week": "/calendar?day=2025-12-14&view=week",
		"/calendar?day=2026-12-01&year=2025": "/calendar?day=2025-12-14",
	} {
		open(from).wantBackToDay(t, "14 December 2025", calendar)
	}
	for _, from := range []string{"", dal, "/recipes", "https://example.com/calendar", "//example.com/calendar?day=2025-12-14", "/calendar?space=someone", "/calendar?space=" + kitchen} {
		p := open(from)
		p.wantBars(t, "Recipes", "true", "")
		if href, text := backLink(t, p); href != dal || text != "Dal" {
			t.Errorf("from %q, the back link is %q to %q, want the recipe", from, text, href)
		}
	}
}

func TestLogACookFromACookOpenedOnTheCalendarKeepsTheWayBack(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	path := b.logCook(t, b.postRecipe(t, "self", "Dal", ""), url.Values{"date": {"2026-12-14"}})
	const calendar = "/calendar?day=2026-12-14&view=week"
	form := b.openLogCook(t, mainLink(t, b.get(calendar), "Dal"))
	form.wantBars(t, "Calendar", "true", "")
	saved := b.post("/cooks/new", with(form.filled(t), url.Values{"title": {"Soup"}}))
	for _, p := range []page{b.get(cancelLink(t, form)), saved} {
		p.wantAt(t, path)
		p.wantBackToDay(t, "14 December", calendar)
	}
}

func TestSeeTheCookOnTheCalendarGoesBackToItsDay(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	form := b.openLogCook(t, "/calendar?day=2026-12-14&view=week")
	saved := b.post("/cooks/new", with(form.filled(t), url.Values{"title": {"Dal"}, "date": {"2026-12-20"}}))
	b.get(savedCookLink(t, saved)).wantBackToDay(t, "20 December", "/calendar?day=2026-12-20&view=week")
}

func yearMonths(t *testing.T, p page, year string) []*xhtml.Node {
	t.Helper()
	main := find(p.doc(t), tag("main"))
	if heading := screenReaderText(find(main, tag("h1"))); heading != year {
		t.Fatalf("%s shows %q, want the year %s:\n%s", p.path, heading, year, p.body)
	}
	return findAll(find(main, tag("ul")), tag("a"))
}

func labels(links []*xhtml.Node) (labels []string) {
	for _, a := range links {
		labels = append(labels, attr(a, "aria-label"))
	}
	return labels
}

func TestAnyMonthIsThreeTapsAwayThroughItsYear(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	month := b.get("/calendar?day=2026-12-14")
	year := b.get(mainLink(t, month, "December 2026"))
	for _, tt := range []struct {
		page page
		want string
	}{{month, "false"}, {year, "true"}} {
		if got := attr(find(find(tt.page.doc(t), tag("h1")), tag("a")), "aria-expanded"); got != tt.want {
			t.Errorf("the title of %s has aria-expanded=%q, want %s", tt.page.path, got, tt.want)
		}
	}
	if got := mainLink(t, year, "2026"); got != "/calendar?day=2026-12-14" {
		t.Errorf("tapping the year's name goes to %q, want the day it was opened from", got)
	}
	if got := mainLink(t, year, "December 2026, 0 cooks, selected"); got != "/calendar?day=2026-12-23" {
		t.Errorf("the current month opens %q, want today", got)
	}

	before := b.get(mainLink(t, year, "Previous year"))
	if got, want := labels(yearMonths(t, before, "2025")), []string{
		"January 2025, 0 cooks", "February 2025, 0 cooks", "March 2025, 0 cooks", "April 2025, 0 cooks", "May 2025, 0 cooks", "June 2025, 0 cooks",
		"July 2025, 0 cooks", "August 2025, 0 cooks", "September 2025, 0 cooks", "October 2025, 0 cooks", "November 2025, 0 cooks", "December 2025, 0 cooks",
	}; !slices.Equal(got, want) {
		t.Errorf("the year before lists %q, want %q", got, want)
	}
	if got, want := mainLink(t, before, "Next year"), "/calendar?day=2026-12-14&year=2026"; got != want {
		t.Errorf("the next year is %q, want %q", got, want)
	}

	july := b.get(mainLink(t, before, "July 2025, 0 cooks"))
	if got := screenReaderText(find(july.doc(t), tag("h1"))); got != "July 2025" {
		t.Errorf("July opens %q, want July 2025", got)
	}
	if got := attr(calendarDayLink(t, july, "2025-07-01"), "aria-label"); got != "Tuesday 1 July, 0 cooks, selected" {
		t.Errorf("July opens with its first day called %q, want it selected", got)
	}
}

func TestTheYearMarksTheCurrentMonthAndTheOneYouCameFrom(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	p := b.get("/calendar?day=2026-07-14&year=2026")
	var current, selected []string
	for _, a := range yearMonths(t, p, "2026") {
		if attr(a, "aria-current") == "date" {
			current = append(current, screenReaderText(a))
		}
		if strings.HasSuffix(attr(a, "aria-label"), ", selected") {
			selected = append(selected, screenReaderText(a))
		}
	}
	for _, a := range yearMonths(t, b.get("/calendar?day=2026-07-14&year=2025"), "2025") {
		if has(a, "aria-current") || strings.HasSuffix(attr(a, "aria-label"), ", selected") {
			t.Errorf("another year marks %q", attr(a, "aria-label"))
		}
	}
	if !slices.Equal(current, []string{"Dec –"}) || !slices.Equal(selected, []string{"Jul –"}) {
		t.Errorf("the year marks %q as current and %q as selected, want December and July", current, selected)
	}
}

func TestAYearCountsEachMonthsCooksInEverySpaceYouAreInAndNoOthers(t *testing.T) {
	george, alex, kitchen := georgeAndAlex(t)
	outsider := signedUp(t, "Sam")
	log := func(b *browser, space string, dates ...string) {
		recipe := b.postRecipe(t, space, "Dal", "")
		for _, date := range dates {
			b.logCook(t, recipe, url.Values{"date": {date}})
		}
	}
	log(george, "self", "2024-12-31", "2025-01-01", "2025-07-14")
	log(george, kitchen, "2025-07-01")
	log(alex, kitchen, "2025-07-14", "2025-07-31", "2025-12-31", "2026-01-01")
	log(alex, "self", "2025-07-14")
	log(outsider, "self", "2025-07-14", "2025-08-01")

	var cooked []string
	for _, month := range labels(yearMonths(t, george.get("/calendar?day=2026-12-14&year=2025"), "2025")) {
		if !strings.Contains(month, ", 0 cooks") {
			cooked = append(cooked, month)
		}
	}
	if want := []string{"January 2025, 1 cook", "July 2025, 4 cooks", "December 2025, 1 cook"}; !slices.Equal(cooked, want) {
		t.Errorf("the months with cooks are %q, want %q", cooked, want)
	}
}

func TestTheYearGoesBackToTheWeekAndOpensAWholeMonth(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	year := b.get(mainLink(t, b.get("/calendar?day=2026-12-16&view=week"), "14–20 December"))
	for name, want := range map[string]string{
		"2026":               "/calendar?day=2026-12-16&view=week",
		"Previous year":      "/calendar?day=2026-12-16&view=week&year=2025",
		"Next year":          "/calendar?day=2026-12-16&view=week&year=2027",
		"Today":              "/calendar?view=week",
		"July 2026, 0 cooks": "/calendar?day=2026-07-01",
	} {
		if got := mainLink(t, year, name); got != want {
			t.Errorf("%s goes to %q, want %q", name, got, want)
		}
	}
}

func TestCalendarIgnoresAYearItCannotRead(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	for _, year := range []string{"", "soon", "-001", "10000"} {
		p := b.get("/calendar?day=2026-12-14&year=" + year)
		p.wantAt(t, "/calendar")
		calendarDayLink(t, p, "2026-12-14")
	}
	for _, year := range []string{"0000", "9999"} {
		if p := b.get("/calendar?day=2026-12-14&year=" + year); p.status != http.StatusOK {
			t.Errorf("the year %s answers %d, want 200", year, p.status)
		}
	}
}

func TestCalendarWeekOutsideThisYearShowsItsYear(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	for day, want := range map[string]string{
		"2026-12-14": "14–20 December",
		"2025-12-14": "8–14 December 2025",
		"2027-02-10": "8–14 February 2027",
		"2025-11-30": "24–30 November 2025",
		"2025-07-01": "30 Jun – 6 Jul 2025",
		"2026-01-01": "29 Dec – 4 Jan",
		"2026-12-31": "28 Dec – 3 Jan",
		"2028-01-01": "27 Dec – 2 Jan 2028",
	} {
		if got := screenReaderText(find(b.get("/calendar?view=week&day="+day).doc(t), tag("h1"))); got != want {
			t.Errorf("the week of %s is called %q, want %q", day, got, want)
		}
	}
}

func TestLogACookFromTheYearGoesBackToTheYearOrTheCooksDay(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	const year = "/calendar?day=2026-12-14&year=2025"
	form := b.openLogCook(t, year)
	form.wantBars(t, "Calendar", "true", "")
	if got := cancelLink(t, form); got != year {
		t.Errorf("Cancel goes to %q, want the year", got)
	}
	if _, to := b.unfollowed(http.MethodPost, "/cooks/new", with(form.filled(t), url.Values{"title": {"Dal"}, "date": {"2025-07-14"}})); to != "/calendar?day=2025-07-14" {
		t.Errorf("Save goes to %q, want the cook's day", to)
	}
}

func calendarWithTwoSpaces(t *testing.T) (b *browser, kitchen string) {
	t.Helper()
	b = signedUpAt(t, "2026-12-23T12:00:00Z")
	kitchen = b.saveSpace(t, b.get("/spaces/new"), "Rodier kitchen", false)
	for _, c := range []struct{ space, title, date string }{
		{"self", "Dal", "2026-12-14"},
		{kitchen, "Soup", "2026-12-14"},
		{kitchen, "Pancakes", "2026-12-15"},
	} {
		b.logCook(t, b.postRecipe(t, c.space, c.title, ""), url.Values{"date": {c.date}})
	}
	return b, kitchen
}

func TestCalendarNarrowedToOneSpaceShowsOnlyItsCooks(t *testing.T) {
	b, kitchen := calendarWithTwoSpaces(t)
	for _, tt := range []struct{ space, name, dish, monday, tuesday, december string }{
		{"self", "Personal", "Dal", "1 cook", "0 cooks", "1 cook"},
		{kitchen, "Rodier kitchen", "Soup", "1 cook", "1 cook", "2 cooks"},
	} {
		address := "/calendar?day=2026-12-14&space=" + tt.space
		p := b.get(address)
		if title, want := textOf(find(p.doc(t), tag("title"))), "December 2026, "+tt.name+" - Recipe box"; title != want {
			t.Errorf("%s has the title %q, want %q", address, title, want)
		}
		rows, _ := listedOn(t, p, "Monday 14 December")
		if len(rows) != 2 || !strings.HasPrefix(rows[0], tt.dish) {
			t.Errorf("%s lists %q, want only %s and the link to log", address, rows, tt.dish)
		}
		mainLink(t, p, "Monday 14 December, "+tt.monday+", selected")
		mainLink(t, p, "Tuesday 15 December, "+tt.tuesday)
		mainLink(t, b.get(address+"&year=2026"), "December 2026, "+tt.december+", selected")
	}
}

func TestEveryLinkOnANarrowedCalendarKeepsItsSpace(t *testing.T) {
	b, _ := calendarWithTwoSpaces(t)
	for _, address := range []string{
		"/calendar?space=self",
		"/calendar?day=2026-12-14&space=self",
		"/calendar?day=2026-12-14&space=self&view=week",
		"/calendar?day=2026-12-14&space=self&year=2026",
		"/calendar?day=2026-12-14&space=self&view=week&year=2025",
	} {
		p := b.get(address)
		links := findAll(find(p.doc(t), tag("main")), func(n *xhtml.Node) bool {
			return n.Data == "a" && attr(n.Parent, "aria-label") != "Spaces"
		})
		for _, a := range append(links, find(topBar(t, p), func(n *xhtml.Node) bool { return screenReaderText(n) == "Log a cook" })) {
			link, err := url.Parse(attr(a, "href"))
			if err != nil {
				t.Fatal(err)
			}
			if from := link.Query().Get("from"); from != "" {
				link, err = url.Parse(from)
				if err != nil {
					t.Fatal(err)
				}
			}
			if link.Path != "/calendar" || link.Query().Get("space") != "self" {
				t.Errorf("on %s, %q goes to %q, which loses the space", address, screenReaderText(a), attr(a, "href"))
			}
		}
	}
}

func TestTheSpaceMenuStaysOnTheSameDayViewAndYear(t *testing.T) {
	b, kitchen := calendarWithTwoSpaces(t)
	for _, address := range []string{
		"/calendar?day=2026-12-14",
		"/calendar?day=2026-12-14&view=week",
		"/calendar?day=2026-12-14&year=2025",
		"/calendar?day=2026-12-14&view=week&year=2025",
	} {
		choices := []struct{ name, address string }{
			{"All spaces", address},
			{"Personal", strings.Replace(address, "2026-12-14", "2026-12-14&space=self", 1)},
			{"Rodier kitchen", strings.Replace(address, "2026-12-14", "2026-12-14&space="+kitchen, 1)},
		}
		for _, picked := range choices {
			var want []string
			for _, choice := range choices {
				current := ""
				if choice == picked {
					current = "page"
				}
				want = append(want, choice.name+" "+choice.address+" "+current)
			}
			p := b.get(picked.address)
			if got := spaceLinks(t, p); !slices.Equal(got, want) {
				t.Errorf("on %s the menu's links, with aria-current:\n%q\nwant\n%q", picked.address, got, want)
			}
			if got, want := screenReaderText(find(p.doc(t), tag("summary"))), "Space: "+picked.name; got != want {
				t.Errorf("on %s the closed menu says %q, want %q", picked.address, got, want)
			}
		}
	}
}

func TestTheCalendarHasNoSpaceMenuWhenYouAreOnlyInPersonal(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	if got := find(find(b.get("/calendar").doc(t), tag("main")), tag("details")); got != nil {
		t.Errorf("the calendar offers %q with only Personal to pick", screenReaderText(got))
	}
}

func TestCalendarAnswersForASpaceYouAreNotInAsRecipesDoes(t *testing.T) {
	b := signedUpAt(t, "2026-12-23T12:00:00Z")
	other := signedUp(t, "Sam")
	theirs := other.saveSpace(t, other.get("/spaces/new"), "Sam's kitchen", false)
	for _, key := range []string{theirs, "someone", ""} {
		recipes, calendar := b.get("/recipes?space="+key), b.get("/calendar?space="+key)
		if calendar.status != http.StatusNotFound || calendar.status != recipes.status || calendar.body != recipes.body {
			t.Errorf("for %q the calendar answers %d %q, want Recipes' %d %q", key, calendar.status, calendar.body, recipes.status, recipes.body)
		}
	}
}

func TestLogACookFromANarrowedCalendarStartsOnItsSpace(t *testing.T) {
	b, kitchen := calendarWithTwoSpaces(t)
	calendar := "/calendar?day=2026-12-14&space=" + kitchen
	p := b.get(calendar)
	for name, form := range map[string]page{
		"the top bar":              b.openLogCook(t, calendar),
		"the selected day":         b.get(mainLink(t, p, "Log a cook on this day")),
		"a day of the week's list": b.get(mainLink(t, p, "Log another cook on Tuesday 15 December")),
	} {
		values := form.filled(t)
		if got := values.Get("space"); got != kitchen {
			t.Errorf("from %s, the form starts on %q, want the kitchen", name, got)
		}
		if got := cancelLink(t, form); got != calendar {
			t.Errorf("from %s, Cancel goes to %q, want %q", name, got, calendar)
		}
	}
}
