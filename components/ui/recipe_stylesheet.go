package ui

import (
	"strings"
	"sync"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

func init() {
	components.RegisterPageStyler(recipeStylesheets)
}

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

// recipeStylesheets returns the extra CSS of the recipes a page uses.
func recipeStylesheets(_ *theme.Theme, root *html.Node) string {
	recipes, _, _ := used(root)
	stylesheets.RLock()
	defer stylesheets.RUnlock()
	var css []string
	for _, r := range recipes {
		css = append(css, stylesheets.css[r.name]...)
	}
	if len(css) == 0 {
		return ""
	}
	return layer(components.LayerRecipes, strings.Join(css, "\n"))
}
