package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grodier/recipe-box/internal/cook"
	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/space"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type recipesPage struct {
	appPage
	SpaceMenu     []spaceChoice
	OnlyYouCanSee bool
	Recipes       []recipeRow
}

type recipeRow struct {
	Path, Title, Site, SpaceNames string
	CookCountText, LastCookedText string
	AverageStars                  string
	Image                         string
}

func (s *Server) recipesHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageAt(navRecipes))
	spaces, err := s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	shown := spaces
	if q := r.URL.Query(); q.Has("space") {
		page.Space, err = findSpace(spaces, q.Get("space"))
		if err != nil {
			s.notFound(w, r)
			return
		}
		shown = []space.Space{page.Space}
	}
	recipes, err := s.recipes.List(r.Context(), spaceIDs(shown))
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "recipes.html", recipesPage{
		appPage:       page,
		SpaceMenu:     newSpaceMenu(r.URL, spaces, page.Space),
		OnlyYouCanSee: len(shown) == 1 && shown[0].Kind == space.Personal,
		Recipes:       recipeRows(recipes, shown, s.today(r)),
	})
}

func recipeRows(recipes []recipe.Recipe, spaces []space.Space, today time.Time) []recipeRow {
	place := make(map[string]int, len(spaces))
	for i, sp := range spaces {
		place[sp.ID] = i
	}
	var dishes [][]recipe.Recipe
	byLink := map[string][]int{}
	placed := map[[2]string]int{}
	for _, rec := range recipes {
		if rec.Link == "" {
			dishes = append(dishes, []recipe.Recipe{rec})
			continue
		}
		key := recipe.LinkKey(rec.Link)
		// Why: a row opens one recipe per space, so a space's nth copy of a
		// link goes in the link's nth row, starting it if there's none yet.
		// Otherwise Recipes could not open a second copy in one space.
		inSpace := [2]string{key, rec.SpaceID}
		n := placed[inSpace]
		placed[inSpace]++
		if n < len(byLink[key]) {
			d := byLink[key][n]
			dishes[d] = append(dishes[d], rec)
			continue
		}
		byLink[key] = append(byLink[key], len(dishes))
		dishes = append(dishes, []recipe.Recipe{rec})
	}

	rows := make([]recipeRow, len(dishes))
	for i, dish := range dishes {
		slices.SortFunc(dish, func(a, b recipe.Recipe) int { return place[a.SpaceID] - place[b.SpaceID] })
		open := dish[0]
		names := make([]string, len(dish))
		cookCount, lastCooked := 0, time.Time{}
		starTotal, ratingCount := 0, 0
		for j, rec := range dish {
			sp := spaces[place[rec.SpaceID]]
			names[j] = sp.Name
			cookCount += rec.CookCount
			starTotal += rec.StarTotal
			ratingCount += rec.RatingCount
			if rec.LastCooked.After(lastCooked) {
				lastCooked = rec.LastCooked
			}
			if sp.Default {
				open = rec
			}
		}
		rows[i] = recipeRow{Path: recipePath(spaces[place[open.SpaceID]].Key, open.TID), Title: open.Title, Site: site(open.Link), Image: open.Image}
		rows[i].CookCountText, rows[i].LastCookedText = cookedText(cookCount, shownDate(lastCooked, today))
		rows[i].AverageStars = formatAverage(starTotal, ratingCount)
		if len(spaces) > 1 {
			rows[i].SpaceNames = strings.Join(names, " · ")
		}
	}
	return rows
}

func cookedText(count int, lastCooked string) (countText, lastText string) {
	switch count {
	case 0:
		return "not cooked yet", ""
	case 1:
		return "cooked once", lastCooked
	case 2:
		return "cooked twice", "last " + lastCooked
	}
	return fmt.Sprintf("cooked %d times", count), "last " + lastCooked
}

type recipeForm struct {
	TID tid.TID
	recipeFields
	validator.Validator
}

type recipeFields struct {
	Title, Link, Image, Description string
}

func sentRecipeFields(r *http.Request) recipeFields {
	return recipeFields{
		Title:       strings.TrimSpace(r.PostForm.Get("title")),
		Link:        strings.TrimSpace(r.PostForm.Get("link")),
		Image:       strings.TrimSpace(r.PostForm.Get("image")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
	}
}

type addRecipePage struct {
	appPage
	Spaces []space.Space
	From   fromPage
	Form   recipeForm
}

func (s *Server) addRecipeHandler(w http.ResponseWriter, r *http.Request) {
	page := addRecipePage{appPage: s.newAppPage(r, formUnder(navRecipes))}
	var err error
	page.Spaces, err = s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.From, err = s.findFromPage(r.Context(), r.URL.Query().Get("from"), page.Spaces)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Space = page.From.space
	page.Form = recipeForm{TID: tid.New()}
	s.render(w, r, http.StatusOK, "add_recipe.html", page)
}

func (s *Server) addRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	page := addRecipePage{appPage: s.newAppPage(r, formUnder(navRecipes))}
	if err := parseForm(w, r); err != nil {
		s.formError(w, r, err)
		return
	}
	id, err := tid.Parse(r.PostForm.Get("tid"))
	if err != nil {
		s.unreadableForm(w, r)
		return
	}
	page.Spaces, err = s.spaces.List(r.Context(), page.Account.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	page.Space, err = findSpace(page.Spaces, r.PostForm.Get("space"))
	if err != nil {
		s.unreadableForm(w, r)
		return
	}
	page.From, err = s.findFromPage(r.Context(), r.PostForm.Get("from"), page.Spaces)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	form := recipeForm{TID: id, recipeFields: sentRecipeFields(r)}
	if r.PostForm.Has("fetch") {
		s.fetchDetails(r.Context(), &form.Validator, &form.recipeFields)
		page.Form = form
		s.render(w, r, formStatus(form.Validator), "add_recipe.html", page)
		return
	}
	rec := checkRecipe(&form.Validator, form.recipeFields)
	if !form.Valid() {
		page.Form = form
		s.render(w, r, http.StatusUnprocessableEntity, "add_recipe.html", page)
		return
	}

	rec.SpaceID, rec.TID, rec.AuthorID = page.Space.ID, id, page.Account.ID
	err = s.recipes.Create(r.Context(), rec)
	if errors.Is(err, recipe.ErrDuplicateTID) {
		saved, err := s.recipes.Get(r.Context(), page.Space.ID, id)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		message := "That didn't save. Please save again."
		if saved.AuthorID == page.Account.ID {
			// Why: a double tap or a retry sends the same form twice, but going
			// Back can send another recipe with a TID already saved.
			if sameDetails(saved, rec) {
				http.Redirect(w, r, recipePath(page.Space.Key, id), http.StatusSeeOther)
				return
			}
			message = "This form already saved a recipe, with different details. Save again to add this as another recipe."
		}
		form.TID = tid.New()
		form.AddNonFieldError(message)
		page.Form = form
		s.render(w, r, http.StatusConflict, "add_recipe.html", page)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, recipePath(page.Space.Key, id), http.StatusSeeOther)
}

const (
	maxTitle       = 200
	maxDescription = 1000
)

func checkRecipe(v *validator.Validator, fields recipeFields) recipe.Recipe {
	v.CheckField(validator.NotBlank(fields.Title), "title", "Give the recipe a title.")
	v.CheckField(validator.MaxChars(fields.Title, maxTitle), "title", "Make the title 200 characters or fewer.")
	v.CheckField(validator.MaxChars(fields.Description, maxDescription), "description", "Make the description 1,000 characters or fewer.")
	return recipe.Recipe{
		Title:       fields.Title,
		Link:        checkLink(v, "link", fields.Link, "That isn't a web address. Paste the link to the recipe."),
		Image:       checkLink(v, "image", fields.Image, "That isn't a web address. Paste the image's link, or leave this empty."),
		Description: fields.Description,
	}
}

func checkLink(v *validator.Validator, field, typed, notALink string) string {
	if typed == "" {
		return ""
	}
	link, ok := recipe.ParseLink(typed)
	v.CheckField(ok, field, notALink)
	v.CheckField(validator.MaxChars(typed, 2000), field, "That link is too long. Paste a link of 2,000 characters or fewer.")
	return link
}

func sameDetails(a, b recipe.Recipe) bool {
	return a.Title == b.Title && a.Link == b.Link && a.Image == b.Image && a.Description == b.Description
}

func (s *Server) fetchDetails(ctx context.Context, v *validator.Validator, fields *recipeFields) {
	v.CheckField(fields.Link != "", "link", "Paste the link to the recipe first.")
	link := checkLink(v, "link", fields.Link, "That isn't a web address. Paste the link to the recipe.")
	if !v.Valid() {
		return
	}
	details, err := s.readPage(ctx, link)
	if err != nil {
		s.logger.InfoContext(ctx, "fetch recipe details", "error", err)
		v.AddNonFieldError("Couldn't read that page. Type a title.")
		return
	}
	fields.Title = cut(details.Title, maxTitle)
	fields.Image = details.Image
	fields.Description = cut(details.Description, maxDescription)
}

func cut(s string, maxChars int) string {
	if r := []rune(s); len(r) > maxChars {
		return strings.TrimSpace(string(r[:maxChars-1])) + "…"
	}
	return s
}

func formStatus(v validator.Validator) int {
	if v.Valid() {
		return http.StatusOK
	}
	return http.StatusUnprocessableEntity
}

type recipePage struct {
	appPage
	Recipe                        recipe.Recipe
	Site                          string
	AddedDate                     string
	AverageStars                  string
	CookCountText, LastCookedText string
	Cooks                         []recipeCook
}

type recipeCook struct {
	Path, Date string
	Reactions  cookReactions
}

func (c recipeCook) FirstNotes() []cook.Reaction {
	c.Reactions.Yours.AuthorName = "You"
	notes := c.Reactions.Notes()
	return notes[:min(len(notes), 2)]
}

func (c recipeCook) OnePersonRatedAndWrote() bool {
	rated, notes := c.Reactions.EveryonesStars(), c.Reactions.Notes()
	return len(rated) == 1 && len(notes) == 1 && rated[0].AuthorID == notes[0].AuthorID
}

func (s *Server) recipeHandler(w http.ResponseWriter, r *http.Request) {
	page := s.newAppPage(r, pageUnder(navRecipes))
	id, err := tid.Parse(chi.URLParam(r, "tid"))
	if err != nil {
		s.notFound(w, r)
		return
	}
	rec, err := s.recipes.Get(r.Context(), page.Space.ID, id)
	if errors.Is(err, recipe.ErrNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	cooks, err := s.cooks.ListForRecipe(r.Context(), page.Space.ID, id)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	reactions, err := s.cooks.ListReactions(r.Context(), cooks)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	byCook := map[tid.TID][]cook.Reaction{}
	for _, reaction := range reactions {
		byCook[reaction.CookTID] = append(byCook[reaction.CookTID], reaction)
	}
	today := s.today(r)
	rows := make([]recipeCook, len(cooks))
	for i, c := range cooks {
		rows[i] = recipeCook{
			Path:      cookPath(page.Space.Key, c.TID),
			Date:      shownDate(c.Date, today),
			Reactions: newCookReactions(byCook[c.TID], page.Account.ID),
		}
	}
	countText, lastText := cookedText(rec.CookCount, shownDate(rec.LastCooked, today))
	s.render(w, r, http.StatusOK, "recipe.html", recipePage{
		appPage:        page,
		Recipe:         rec,
		Site:           site(rec.Link),
		AddedDate:      shownDate(rec.CreatedAt.UTC(), s.now().UTC()),
		AverageStars:   formatAverage(rec.StarTotal, rec.RatingCount),
		CookCountText:  countText,
		LastCookedText: lastText,
		Cooks:          rows,
	})
}

func site(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func shownDate(t, today time.Time) string {
	if t.Year() == today.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}
