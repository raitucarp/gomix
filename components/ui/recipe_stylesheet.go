package ui

import (
	"slices"
	"sync"
)

// stylesheets holds the extra CSS of each recipe, by recipe name.
var stylesheets = struct {
	sync.RWMutex
	css map[string][]string
}{css: map[string][]string{}}

// RecipeStylesheet adds css to every page that uses the recipe, in the
// recipes layer after the recipes' own rules. It is for what utilities
// cannot express, such as @keyframes and vendor pseudo-elements
// (::-webkit-progress-value). Keep the CSS in a file the component embeds,
// never in a Go string literal.
func RecipeStylesheet(css string) RecipeOption {
	return func(r *Recipe) {
		stylesheets.Lock()
		defer stylesheets.Unlock()
		stylesheets.css[r.name] = append(stylesheets.css[r.name], css)
	}
}

// extraStylesheets returns the extra CSS of a recipe, which follows its
// own rules in its stylesheet.
func extraStylesheets(r *Recipe) []string {
	stylesheets.RLock()
	defer stylesheets.RUnlock()
	return slices.Clone(stylesheets.css[r.name])
}
