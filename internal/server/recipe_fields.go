package server

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/validator"
)

type recipeFields struct {
	Title, Link, Ingredients, Steps, Description, Image string
	TheirVersion                                        recipe.Recipe
}

type theirText struct{ SavedBy, Text string }

func (f recipeFields) Theirs() map[string]theirText {
	if f.TheirVersion.TID == "" {
		return nil
	}
	return differences(f.TheirVersion, checkRecipe(&validator.Validator{}, f))
}

func differences(theirs, yours recipe.Recipe) map[string]theirText {
	differ := map[string]theirText{}
	for field, text := range map[string]struct{ theirs, yours string }{
		"title":       {theirs.Title, yours.Title},
		"link":        {theirs.Link, yours.Link},
		"ingredients": {joinLines(theirs.Ingredients), joinLines(yours.Ingredients)},
		"steps":       {joinLines(theirs.Steps), joinLines(yours.Steps)},
		"description": {theirs.Description, yours.Description},
		"image":       {theirs.Image, yours.Image},
	} {
		if text.theirs != text.yours {
			differ[field] = theirText{SavedBy: theirs.ChangedByName, Text: text.theirs}
		}
	}
	return differ
}

func sentRecipeFields(r *http.Request) recipeFields {
	return recipeFields{
		Title:       strings.TrimSpace(r.PostForm.Get("title")),
		Link:        strings.TrimSpace(r.PostForm.Get("link")),
		Ingredients: strings.TrimSpace(r.PostForm.Get("ingredients")),
		Steps:       strings.TrimSpace(r.PostForm.Get("steps")),
		Description: strings.TrimSpace(r.PostForm.Get("description")),
		Image:       strings.TrimSpace(r.PostForm.Get("image")),
	}
}

func joinLines(lines []string) string { return strings.Join(lines, "\n") }

func splitLines(text string) []string {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

const (
	maxTitle = 200
	// Why: 2,000 characters as typed, plus the https:// added to a link without one.
	maxLink        = 2008
	maxIngredients = 10_000
	maxSteps       = 20_000
	maxDescription = 1000
)

func checkRecipe(v *validator.Validator, fields recipeFields) recipe.Recipe {
	v.CheckField(validator.NotBlank(fields.Title), "title", "Give the recipe a title.")
	v.CheckField(validator.MaxChars(fields.Title, maxTitle), "title", "Make the title 200 characters or fewer.")
	v.CheckLongText("ingredients", fields.Ingredients, maxIngredients)
	v.CheckLongText("steps", fields.Steps, maxSteps)
	v.CheckLongText("description", fields.Description, maxDescription)
	return recipe.Recipe{
		Title:       fields.Title,
		Link:        checkLink(v, "link", fields.Link, "That isn't a web address. Paste the link to the recipe."),
		Image:       checkLink(v, "image", fields.Image, "That isn't a web address. Paste the image's link, or leave this empty."),
		Description: fields.Description,
		Ingredients: splitLines(fields.Ingredients),
		Steps:       splitLines(fields.Steps),
	}
}

func checkLink(v *validator.Validator, field, typed, notALink string) string {
	if typed == "" {
		return ""
	}
	link, ok := recipe.ParseLink(typed)
	if !ok {
		v.AddFieldError(field, notALink)
		return typed
	}
	v.CheckField(validator.MaxChars(link, maxLink), field, "That link is too long. Paste a link of 2,000 characters or fewer.")
	return link
}

func sameDetails(a, b recipe.Recipe) bool {
	return len(differences(a, b)) == 0
}

func (s *Server) fetchDetails(ctx context.Context, v *validator.Validator, fields *recipeFields) {
	v.CheckField(fields.Link != "", "link", "Paste the link to the recipe first.")
	link := checkLink(v, "link", fields.Link, "That isn't a web address. Paste the link to the recipe.")
	if !v.Valid() {
		return
	}
	details, err := s.readPage(ctx, link)
	if err == nil && details.Title == "" {
		err = fmt.Errorf("%s has no title", link)
	}
	if err != nil {
		s.logger.Info("fetch recipe details", "error", err)
		v.AddNonFieldError("Couldn't read that page. Type a title.")
		return
	}
	fields.Title = cut(details.Title, maxTitle)
	if image, ok := recipe.ParseLink(details.Image); ok && validator.MaxChars(image, maxLink) {
		fields.Image = image
	}
	fields.Description = cmp.Or(cut(details.Description, maxDescription), fields.Description)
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
