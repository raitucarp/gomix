package ui

import (
	"slices"
	"testing"
)

func TestRecipeValues(t *testing.T) {
	recipe := NewRecipe("values-test",
		RecipeVariant(KeySize, "sm"),
		RecipeVariant(KeyVariant, "solid"),
		RecipeVariant(KeySize, "lg"),
		RecipeVariant(KeySize, "sm"),
	)
	if got := recipe.Values(KeySize); !slices.Equal(got, []string{"sm", "lg"}) {
		t.Errorf("Values(KeySize) = %v, want [sm lg]", got)
	}
	if got := recipe.Values(KeyOrientation); got != nil {
		t.Errorf("Values(KeyOrientation) = %v, want none", got)
	}
}
