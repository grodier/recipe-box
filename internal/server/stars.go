package server

import (
	"errors"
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
	stars, err := strconv.Atoi(r.PostForm.Get("stars"))
	if err != nil || stars < 0 || stars > 5 {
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
	if errors.Is(err, cook.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	a, _ := currentAccount(r)
	err = s.cooks.SaveStars(r.Context(), cook.Reaction{SpaceID: sp.ID, TID: tid.New(), AuthorID: a.ID, CookTID: id, Stars: stars})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, cookPath(sp.Key, id), http.StatusSeeOther)
}

// OthersStars is every reaction with stars but yours.
func (p cookPage) OthersStars() []cook.Reaction {
	var others []cook.Reaction
	for _, r := range p.Reactions {
		if r.Stars != 0 && r.AuthorID != p.Account.ID {
			others = append(others, r)
		}
	}
	return others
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

// StarSummary is nil while four or fewer other people have rated the cook:
// their names fit on a line, and an average of so few hides who disagrees.
func (p cookPage) StarSummary() *starSummary {
	rated := p.OthersStars()
	if len(rated) <= 4 {
		return nil
	}
	if yours := p.YourReaction(); yours.Stars != 0 {
		yours.AuthorName = "You"
		rated = append([]cook.Reaction{yours}, rated...)
	}
	summary := starSummary{People: len(rated)}
	total := 0
	for stars := 5; stars >= 1; stars-- {
		var names []string
		for _, r := range rated {
			if r.Stars == stars {
				names = append(names, r.AuthorName)
				total += stars
			}
		}
		if names != nil {
			summary.Groups = append(summary.Groups, starGroup{Stars: stars, Names: strings.Join(names, ", ")})
		}
	}
	average := float64(total) / float64(len(rated))
	summary.Average = strconv.FormatFloat(math.Round(average*10)/10, 'f', -1, 64)
	return &summary
}
