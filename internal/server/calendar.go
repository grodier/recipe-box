package server

import (
	"context"
	"net/http"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
)

type calendarPage struct {
	appPage
	View  string
	Month calendarMonth
	Year  *calendarYear
}

type calendarMonth struct {
	Weeks          [][]calendarDay
	SelectedDay    calendarDay
	SelectedWeek   calendarWeek
	Previous, Next time.Time
}

type calendarYear struct {
	First, Previous, Next time.Time
	Months                []yearMonth
}

type yearMonth struct {
	DayToOpen       time.Time
	CookCount       int
	Selected, Today bool
}

type calendarWeek struct {
	Name           string
	Days           []calendarDay
	Previous, Next time.Time
}

type calendarDay struct {
	Date                                  time.Time
	Cooks                                 []calendarCook
	Selected, Today, Future, OutsideMonth bool
}

type calendarCook struct {
	Path, Title, SpaceName, AverageStars string
}

func (s *Server) calendarHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageAt(navCalendar))
	spaces, err := s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	today := s.today(r)
	selected, err := time.Parse(time.DateOnly, r.URL.Query().Get("day"))
	if err != nil {
		selected = today
	}
	calendar := calendarPage{appPage: page, View: r.URL.Query().Get("view")}
	var cooksByDay map[string][]calendarCook
	if year, yearErr := time.Parse("2006", r.URL.Query().Get("year")); yearErr == nil {
		var cooks []cook.Cook
		cooks, err = s.cooks.ListForDays(r.Context(), spaceIDs(spaces), year, year.AddDate(1, 0, -1))
		calendar.Year = newCalendarYear(year, selected, today, cooks)
	} else {
		first, last := wholeWeeksOfMonth(selected)
		cooksByDay, err = s.calendarCooksByDay(r.Context(), spaces, first, last, page.Address)
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	calendar.Month = newCalendarMonth(selected, today, cooksByDay)
	s.render(w, r, http.StatusOK, "calendar.html", calendar)
}

func wholeWeeksOfMonth(selected time.Time) (first, last time.Time) {
	first = firstOfMonth(selected)
	last = first.AddDate(0, 1, -1)
	return first.AddDate(0, 0, -daysAfterMonday(first)), last.AddDate(0, 0, 6-daysAfterMonday(last))
}

func firstOfMonth(day time.Time) time.Time { return day.AddDate(0, 0, 1-day.Day()) }

func daysAfterMonday(day time.Time) int { return (int(day.Weekday()) + 6) % 7 }

func (s *Server) calendarCooksByDay(ctx context.Context, spaces []space.Space, first, last time.Time, address string) (map[string][]calendarCook, error) {
	cooks, err := s.cooks.ListForDays(ctx, spaceIDs(spaces), first, last)
	if err != nil {
		return nil, err
	}
	reactions, err := s.cooks.ListReactions(ctx, cooks)
	if err != nil {
		return nil, err
	}
	type cookID struct {
		spaceID string
		tid     tid.TID
	}
	byCook := map[cookID][]cook.Reaction{}
	for _, r := range reactions {
		id := cookID{r.SpaceID, r.CookTID}
		byCook[id] = append(byCook[id], r)
	}
	spaceByID := map[string]space.Space{}
	for _, sp := range spaces {
		spaceByID[sp.ID] = sp
	}
	byDay := map[string][]calendarCook{}
	for _, c := range cooks {
		sp := spaceByID[c.SpaceID]
		shown := calendarCook{Path: cookPathFrom(sp.Key, c.TID, address), Title: c.RecipeTitle}
		shown.AverageStars, _ = averageStars(byCook[cookID{c.SpaceID, c.TID}])
		if len(spaces) > 1 {
			shown.SpaceName = sp.Name
		}
		day := c.Date.Format(time.DateOnly)
		byDay[day] = append(byDay[day], shown)
	}
	return byDay, nil
}

func newCalendarMonth(selected, today time.Time, cooksByDay map[string][]calendarCook) calendarMonth {
	month := calendarMonth{
		Previous: dayToOpen(firstOfMonth(selected).AddDate(0, -1, 0), today),
		Next:     dayToOpen(firstOfMonth(selected).AddDate(0, 1, 0), today),
	}
	first, last := wholeWeeksOfMonth(selected)
	for monday := first; monday.Before(last); monday = monday.AddDate(0, 0, 7) {
		week := make([]calendarDay, 7)
		for i := range week {
			date := monday.AddDate(0, 0, i)
			week[i] = calendarDay{
				Date:         date,
				Cooks:        cooksByDay[date.Format(time.DateOnly)],
				Selected:     date.Equal(selected),
				Today:        date.Equal(today),
				Future:       date.After(today),
				OutsideMonth: date.Month() != selected.Month(),
			}
			if week[i].Selected {
				month.SelectedDay = week[i]
				month.SelectedWeek = calendarWeek{Name: weekName(monday, today), Days: week, Previous: date.AddDate(0, 0, -7), Next: date.AddDate(0, 0, 7)}
			}
		}
		month.Weeks = append(month.Weeks, week)
	}
	return month
}

func dayToOpen(first, today time.Time) time.Time {
	if firstOfMonth(today).Equal(first) {
		return today
	}
	return first
}

func newCalendarYear(first, selected, today time.Time, cooks []cook.Cook) *calendarYear {
	year := &calendarYear{First: first, Previous: first.AddDate(-1, 0, 0), Next: first.AddDate(1, 0, 0), Months: make([]yearMonth, 12)}
	for i := range year.Months {
		month := first.AddDate(0, i, 0)
		year.Months[i] = yearMonth{
			DayToOpen: dayToOpen(month, today),
			Selected:  month.Equal(firstOfMonth(selected)),
			Today:     month.Equal(firstOfMonth(today)),
		}
	}
	for _, c := range cooks {
		year.Months[c.Date.Month()-1].CookCount++
	}
	return year
}

func weekName(monday, today time.Time) string {
	sunday := monday.AddDate(0, 0, 6)
	name := monday.Format("2 Jan") + " – " + sunday.Format("2 Jan")
	if monday.Month() == sunday.Month() {
		name = monday.Format("2") + "–" + sunday.Format("2 January")
	}
	if sunday.Year() != today.Year() {
		name += sunday.Format(" 2006")
	}
	return name
}

type cooksInCell struct{ Shown, More []calendarCook }

func (d calendarDay) Dots() cooksInCell { return d.firstCooks(3) }

func (d calendarDay) DishNames() cooksInCell {
	if len(d.Cooks) == 3 {
		return d.firstCooks(3)
	}
	return d.firstCooks(2)
}

func (d calendarDay) firstCooks(n int) cooksInCell {
	n = min(n, len(d.Cooks))
	return cooksInCell{Shown: d.Cooks[:n], More: d.Cooks[n:]}
}
