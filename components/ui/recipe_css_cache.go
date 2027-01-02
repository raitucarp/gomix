package ui

import (
	"slices"

	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/internal/boundedcache"
	"github.com/raitucarp/gomix/theme"
)

// compiledRecipeLimit is how many bytes of compiled rules the cache of
// compiled recipes holds in each of its two generations: far more than
// every registered recipe for a few themes and scopes, while recipes
// derived for every page, as a design system may, cannot make it grow
// without end.
const compiledRecipeLimit = 16 << 20

// compiledRecipeKey is everything a recipe's compiled rules depend on: the
// recipe, which never changes once made (Extend and Derive make new ones);
// the theme its styles are made with; the scope the rules are inside; and
// the revision of the glyph replacements, since a style may draw a glyph,
// as the select's native picker does, and ReplaceGlyph must show on the
// next page. A theme preset makes a new theme, so it is a new key too.
type compiledRecipeKey struct {
	recipe        *Recipe
	theme         *theme.Theme
	scope         string
	glyphRevision uint64
}

// compiledRecipes holds the rules each recipe compiled to, so a recipe is
// compiled once for every page that uses it rather than for each.
var compiledRecipes = boundedcache.New(compiledRecipeLimit, func(key compiledRecipeKey, rules []string) int {
	weight := len(key.scope)
	for _, rule := range rules {
		weight += len(rule)
	}
	return weight
})

// compiledRules returns the recipe's rules for the theme inside scope,
// compiling them when the cache lacks them. Each caller gets a slice of
// its own, which it may change or append to.
func (r *Recipe) compiledRules(t *theme.Theme, scope string) []string {
	// The revision is read before compiling: should a glyph be replaced
	// meanwhile, the rules are kept under the earlier revision, which no
	// later page asks for.
	key := compiledRecipeKey{recipe: r, theme: t, scope: scope, glyphRevision: glyph.Revision()}
	rules, found := compiledRecipes.Get(key)
	if !found {
		rules = r.compile(t, scope)
		compiledRecipes.Put(key, rules)
	}
	return slices.Clone(rules)
}
