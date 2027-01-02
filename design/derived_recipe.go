package design

import (
	"sync"

	"github.com/raitucarp/gomix/components/ui"
)

// derivedRecipe keeps a component's recipe with a design system's options
// applied, so every page gets the same recipe and the compiled rules
// components/ui keeps for a recipe serve them all, instead of a new recipe
// being derived, and compiled, for each page. It derives the recipe again
// only when the component's registered recipe is replaced, as Extend and
// NewRecipe replace it, so the change shows on the next page. Pages render
// at once, so it is safe for concurrent use.
type derivedRecipe struct {
	mutex sync.Mutex
	// from is the registered recipe recipe was derived from.
	from   *ui.Recipe
	recipe *ui.Recipe
}

// of returns registered with options applied, derived once for each
// registered recipe.
func (derived *derivedRecipe) of(registered *ui.Recipe, options []ui.RecipeOption) *ui.Recipe {
	derived.mutex.Lock()
	defer derived.mutex.Unlock()
	if derived.from != registered {
		derived.recipe = registered.Derive(options...)
		derived.from = registered
	}
	return derived.recipe
}
