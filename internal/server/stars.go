package server

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/tid"
)

func (s *Server) starsFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		formError(w, err)
		return
	}
	stars, ok := sentStars(r)
	if !ok {
		http.Error(w, "That form couldn't be read.", http.StatusBadRequest)
		return
	}
	id, err := tid.Parse(chi.URLParam(r, "tid"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	sp := currentSpace(r)
	_, err = s.cooks.Get(r.Context(), sp.ID, id)
	if err != nil {
		s.cookError(w, r, err)
		return
	}
	a, _ := currentAccount(r)
	err = s.cooks.SaveStars(r.Context(), cook.Reaction{SpaceID: sp.ID, TID: tid.New(), AuthorID: a.ID, CookTID: id, Stars: stars})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, cookPathFrom(sp.Key, id, r.PostForm.Get("from")), http.StatusSeeOther)
}

func sentStars(r *http.Request) (stars int, ok bool) {
	stars, err := strconv.Atoi(r.PostForm.Get("stars"))
	return stars, err == nil && stars >= 0 && stars <= 5
}

func (c cookReactions) OthersStars() []cook.Reaction {
	var others []cook.Reaction
	for _, r := range c.Others {
		if r.Stars != 0 {
			others = append(others, r)
		}
	}
	return others
}

func (c cookReactions) EveryonesStars() []cook.Reaction {
	others := c.OthersStars()
	if c.Yours.Stars == 0 {
		return others
	}
	yours := c.Yours
	yours.AuthorName = "You"
	return append([]cook.Reaction{yours}, others...)
}

type starSummary struct {
	Average string
	People  int
	Groups  []starGroup
}

type starGroup struct {
	Stars int
	Names string
}

func (c cookReactions) StarSummary() *starSummary {
	// Why: an average of so few hides who disagrees.
	if len(c.OthersStars()) <= 4 {
		return nil
	}
	rated := c.EveryonesStars()
	var summary starSummary
	summary.Average, summary.People = averageStars(rated)
	for stars := 5; stars >= 1; stars-- {
		var names []string
		for _, r := range rated {
			if r.Stars == stars {
				names = append(names, r.AuthorName)
			}
		}
		if names != nil {
			summary.Groups = append(summary.Groups, starGroup{Stars: stars, Names: strings.Join(names, ", ")})
		}
	}
	return &summary
}

func averageStars(reactions []cook.Reaction) (average string, ratings int) {
	total := 0
	for _, r := range reactions {
		if r.Stars != 0 {
			total += r.Stars
			ratings++
		}
	}
	return formatAverage(total, ratings), ratings
}

func formatAverage(starTotal, ratingCount int) string {
	if ratingCount == 0 {
		return ""
	}
	mean := float64(starTotal) / float64(ratingCount)
	return strconv.FormatFloat(math.Round(mean*10)/10, 'f', -1, 64)
}
