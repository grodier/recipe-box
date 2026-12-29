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

const (
	maxTitle       = 200
	maxLink        = 2000
	maxDescription = 1000
)

func checkRecipe(v *validator.Validator, fields recipeFields) recipe.Recipe {
	v.CheckField(validator.NotBlank(fields.Title), "title", "Give the recipe a title.")
	v.CheckField(validator.MaxChars(fields.Title, maxTitle), "title", "Make the title 200 characters or fewer.")
	v.CheckLongText("description", fields.Description, maxDescription)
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
	// Why: saving adds https:// to a link typed without one, and Edit shows the saved link.
	v.CheckField(validator.MaxChars(strings.TrimPrefix(typed, "https://"), maxLink), field, "That link is too long. Paste a link of 2,000 characters or fewer.")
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
