package server

import (
	"errors"
	"net/http"

	"github.com/grodier/recipe-box/internal/recipe"
	"github.com/grodier/recipe-box/internal/tid"
	"github.com/grodier/recipe-box/internal/validator"
)

type editRecipeForm struct {
	OpenedVersionTID tid.TID
	recipeFields
	validator.Validator
}

type editRecipePage struct {
	appPage
	Recipe recipe.Recipe
	Form   editRecipeForm
}

func (s *Server) editRecipeHandler(w http.ResponseWriter, r *http.Request) {
	rec, err := s.recipeInAddress(r)
	if err != nil {
		s.recipeError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "edit_recipe.html", editRecipePage{
		appPage: s.newAppPage(r, formUnder(navRecipes)),
		Recipe:  rec,
		Form: editRecipeForm{
			OpenedVersionTID: rec.VersionTID,
			recipeFields: recipeFields{
				Title: rec.Title, Link: rec.Link, Ingredients: joinLines(rec.Ingredients), Steps: joinLines(rec.Steps),
				Description: rec.Description, Image: rec.Image,
			},
		},
	})
}

func (s *Server) editRecipeFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := parseForm(w, r); err != nil {
		s.formError(w, r, err)
		return
	}
	page := editRecipePage{appPage: s.newAppPage(r, formUnder(navRecipes))}
	var err error
	page.Recipe, err = s.recipeInAddress(r)
	if err != nil {
		s.recipeError(w, r, err)
		return
	}
	opened, err := tid.Parse(r.PostForm.Get("opened_version"))
	if err != nil {
		s.unreadableForm(w, r)
		return
	}
	page.Form = editRecipeForm{OpenedVersionTID: opened, recipeFields: sentRecipeFields(r)}
	form := &page.Form
	openedVersion, err := s.recipes.GetVersion(r.Context(), page.Space.ID, page.Recipe.TID, opened)
	if errors.Is(err, recipe.ErrNotFound) {
		s.unreadableForm(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if r.PostForm.Has("comparing") {
		form.TheirVersion = openedVersion
	}
	if r.PostForm.Has("fetch") {
		s.fetchDetails(r.Context(), &form.Validator, &form.recipeFields)
		s.render(w, r, formStatus(form.Validator), "edit_recipe.html", page)
		return
	}
	edited := checkRecipe(&form.Validator, form.recipeFields)
	if !form.Valid() {
		s.render(w, r, http.StatusUnprocessableEntity, "edit_recipe.html", page)
		return
	}

	// Why: a version saved before a tidying rule existed would make an untouched form look edited.
	openedVersion.Ingredients = recipe.TidyIngredients(joinLines(openedVersion.Ingredients))
	openedVersion.Steps = recipe.TidySteps(joinLines(openedVersion.Steps))
	if !sameDetails(openedVersion, edited) {
		err = s.recipes.SaveVersion(r.Context(), recipe.Version{
			SpaceID: page.Space.ID, TID: tid.New(), AuthorID: page.Account.ID,
			RecipeTID: page.Recipe.TID, ReplacesTID: form.OpenedVersionTID,
			Title: edited.Title, Link: edited.Link, Image: edited.Image, Description: edited.Description,
			Ingredients: edited.Ingredients, Steps: edited.Steps,
		})
	}
	if errors.Is(err, recipe.ErrVersionReplaced) {
		page.Recipe, err = s.recipeInAddress(r)
		// Why: if the newer version matches this one, it's a double tap.
		if err == nil && !sameDetails(page.Recipe, edited) {
			form.OpenedVersionTID, form.TheirVersion = page.Recipe.VersionTID, page.Recipe
			form.AddNonFieldError(page.Recipe.ChangedByName + " changed this recipe since you opened it. Save again to replace it with yours.")
			s.render(w, r, http.StatusConflict, "edit_recipe.html", page)
			return
		}
	}
	if err != nil {
		s.recipeError(w, r, err)
		return
	}
	http.Redirect(w, r, recipePath(page.Space.Key, page.Recipe.TID), http.StatusSeeOther)
}
