package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
)

type calendarPage struct {
	appPage
	Month calendarMonth
}

type calendarMonth struct {
	Weeks          [][]calendarDay
	Selected       calendarDay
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
	first, last := calendarDays(selected)
	cooks, err := s.listCalendarCooks(r.Context(), spaces, first, last)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "calendar.html", calendarPage{
		appPage: page,
		Month:   newCalendarMonth(selected, today, cooks),
	})
}

func calendarDays(selected time.Time) (first, last time.Time) {
	first = firstOfMonth(selected)
	last = first.AddDate(0, 1, -1)
	return first.AddDate(0, 0, -daysAfterMonday(first)), last.AddDate(0, 0, 6-daysAfterMonday(last))
}

func firstOfMonth(day time.Time) time.Time { return day.AddDate(0, 0, 1-day.Day()) }

func daysAfterMonday(day time.Time) int { return (int(day.Weekday()) + 6) % 7 }

func (s *Server) listCalendarCooks(ctx context.Context, spaces []space.Space, first, last time.Time) (map[string][]calendarCook, error) {
	cooks, err := s.cooks.ListForDays(ctx, spaceIDs(spaces), first, last)
	if err != nil {
		return nil, err
	}
	cookTIDs := make([]tid.TID, len(cooks))
	for i, c := range cooks {
		cookTIDs[i] = c.TID
	}
	reactions, err := s.cooks.ListReactions(ctx, spaceIDs(spaces), cookTIDs)
	if err != nil {
		return nil, err
	}
	// Why: two spaces can each have a cook with the same TID.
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
		shown := calendarCook{Path: cookPath(sp.Key, c.TID), Title: c.RecipeTitle}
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
	first, last := calendarDays(selected)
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
				month.Selected = week[i]
			}
		}
		month.Weeks = append(month.Weeks, week)
	}
	return month
}

func dayToOpen(firstOfMonth, today time.Time) time.Time {
	if today.Year() == firstOfMonth.Year() && today.Month() == firstOfMonth.Month() {
		return today
	}
	return firstOfMonth
}

// Label is what a screen reader hears for the day in the month.
func (d calendarDay) Label() string {
	label := d.Date.Format("Monday 2 January")
	switch count := len(d.Cooks); {
	case count == 1:
		label += ", 1 cook"
	case count > 1:
		label += fmt.Sprintf(", %d cooks", count)
	case !d.Future:
		label += ", no cooks"
	}
	if d.Selected {
		label += ", selected"
	}
	return label
}

type cooksThatFit struct {
	Cooks []calendarCook
	More  int
}

func (d calendarDay) Dots() cooksThatFit { return d.firstCooks(3) }

func (d calendarDay) Names() cooksThatFit {
	if len(d.Cooks) == 3 {
		return d.firstCooks(3)
	}
	return d.firstCooks(2)
}

func (d calendarDay) firstCooks(n int) cooksThatFit {
	n = min(n, len(d.Cooks))
	return cooksThatFit{Cooks: d.Cooks[:n], More: len(d.Cooks) - n}
}
