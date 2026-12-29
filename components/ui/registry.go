package ui

import (
	"maps"
	"slices"
	"sync"
)

// registry holds every recipe by name.
var registry = struct {
	sync.RWMutex
	recipes map[string]*Recipe
}{recipes: map[string]*Recipe{}}

func register(r *Recipe) {
	registry.Lock()
	defer registry.Unlock()
	registry.recipes[r.name] = r
}

// RecipeByName returns the recipe registered under name.
func RecipeByName(name string) (*Recipe, bool) {
	registry.RLock()
	defer registry.RUnlock()
	r, ok := registry.recipes[name]
	return r, ok
}

// RecipeNames returns the names of every registered recipe, sorted.
func RecipeNames() []string {
	registry.RLock()
	defer registry.RUnlock()
	return slices.Sorted(maps.Keys(registry.recipes))
}
