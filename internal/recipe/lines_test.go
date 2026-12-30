package recipe

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestTidyingPastedText(t *testing.T) {
	for _, tt := range []struct {
		pasted             string
		ingredients, steps []string
	}{
		{"- 1½ cups flour", []string{"1½ cups flour"}, []string{"1½ cups flour"}},
		{"*Not included", []string{"*Not included"}, []string{"*Not included"}},
		{"~5 tomatoes", []string{"~5 tomatoes"}, []string{"~5 tomatoes"}},
		{"-1 cup", []string{"-1 cup"}, []string{"-1 cup"}},
		{"1.Preheat", []string{"1.Preheat"}, []string{"Preheat"}},
		{"Step 2: Stir", []string{"Step 2: Stir"}, []string{"Stir"}},
		{"Step 3", []string{"Step 3"}, nil},
		{"1.5 cups stock go in", []string{"1.5 cups stock go in"}, []string{"1.5 cups stock go in"}},
		{"350. Cool", []string{"350. Cool"}, []string{"350. Cool"}},
		{"Step 2 can wait", []string{"Step 2 can wait"}, []string{"Step 2 can wait"}},
		{"1. 2 eggs", []string{"1. 2 eggs"}, []string{"2 eggs"}},
		{"1. For the sauce:", []string{"1. For the sauce:"}, []string{"For the sauce:"}},

		{"▢ salt\n☐ salt\n□ salt\n• salt\n◦ salt\n▪ salt\n● salt", slices.Repeat([]string{"salt"}, 7), slices.Repeat([]string{"salt"}, 7)},
		{"[ ] salt\n[x] salt\n- salt\n– salt\n— salt\n* salt\n+ salt", slices.Repeat([]string{"salt"}, 7), slices.Repeat([]string{"salt"}, 7)},
		{"▢1 cup rice\n▪\ufe0f 1 cup rice\n▪\ufe0e 1 cup rice\n-\u00a01 cup rice", slices.Repeat([]string{"1 cup rice"}, 4), slices.Repeat([]string{"1 cup rice"}, 4)},
		{"\r\n  salt \r\n \t\r\n•\r\n- \r\n", []string{"salt"}, []string{"salt"}},
		{"12) Stir\n1.) Stir\nSTEP 4. Stir\nStep 5 – Stir\n• 6. Stir", []string{"12) Stir", "1.) Stir", "STEP 4. Stir", "Step 5 – Stir", "6. Stir"}, slices.Repeat([]string{"Stir"}, 5)},
		{"Step\u00a01: Stir\nStep  2  : Stir\nStep 3.) Stir", []string{"Step 1: Stir", "Step 2 : Stir", "Step 3.) Stir"}, slices.Repeat([]string{"Stir"}, 3)},
		{"7\n8.\nStep 9:", []string{"7", "8.", "Step 9:"}, nil},
		{"1.)5 cups go in\nStep 2.)3 eggs", []string{"1.)5 cups go in", "Step 2.)3 eggs"}, []string{"1.)5 cups go in", "Step 2.)3 eggs"}},
		{"Step 2-3 minutes later, stir", []string{"Step 2-3 minutes later, stir"}, []string{"Step 2-3 minutes later, stir"}},

		{"▢ - salt", []string{"salt"}, []string{"salt"}},
		{"1. • Step 1: Stir", []string{"1. • Step 1: Stir"}, []string{"Stir"}},
	} {
		for box, tidied := range map[string]struct {
			tidy func(string) []string
			want []string
		}{
			"ingredients": {TidyIngredients, tt.ingredients},
			"steps":       {TidySteps, tt.steps},
		} {
			got := tidied.tidy(tt.pasted)
			if !slices.Equal(got, tidied.want) {
				t.Errorf("%q in %s = %q, want %q", tt.pasted, box, got, tidied.want)
			}
			if again := tidied.tidy(strings.Join(got, "\n")); !slices.Equal(again, got) {
				t.Errorf("%q in %s saved again = %q, want it unchanged: %q", tt.pasted, box, again, got)
			}
		}
	}
}

func TestALineEndingInAColonIsAHeading(t *testing.T) {
	recipe := Recipe{
		Ingredients: []string{"salt", "For the sauce:", "1 cup flour:", "½ cup milk:", ".5 cup oil:", ":", "To serve:"},
		Steps:       []string{"Day 1:", "2 hours ahead:", "Stir.", "Fry: gently."},
	}
	if got, want := recipe.IngredientSections(), []Section{
		{Lines: []string{"salt"}},
		{Heading: "For the sauce", Lines: []string{"1 cup flour:", "½ cup milk:", ".5 cup oil:", ":"}},
		{Heading: "To serve"},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("ingredient sections = %q, want %q", got, want)
	}
	if got, want := recipe.StepSections(), []Section{
		{Heading: "Day 1"},
		{Heading: "2 hours ahead", Lines: []string{"Stir.", "Fry: gently."}},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("step sections = %q, want %q", got, want)
	}
}
