package ui

import (
	"iter"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

func init() {
	components.RegisterPageStylesheets(pageStylesheets)
}

// pageStylesheets prepares a page tree for rendering and returns the
// stylesheets for what it uses: the semantic tokens and the palettes it
// selects, then one for each recipe of the parts it contains, holding the
// recipe's rules and its extra stylesheets, followed by its forced-colours
// rules in the accessibility layer. Pages using the same recipe
// share its stylesheet. Variant attributes are copied from each
// component's root to its parts. Then the parts of a recipe found by class
// alone lose the attributes that named their recipe. It returns none for a page that uses no
// recipe, palette or token, which then renders exactly as before.
//
// The stylesheets use the layers declared by components.LayerOrder.
// Importing this package registers pageStylesheets with every page.
func pageStylesheets(t *theme.Theme, root *html.Node) []string {
	recipes, palettes, tokens := used(root)
	if len(recipes) == 0 && len(palettes) == 0 && !tokens {
		return nil
	}
	propagateVariants(root)
	dropPartAttributes(root)

	stylesheets := []string{layer(components.LayerTokens, tokensCSS(palettes))}
	for _, r := range recipes {
		stylesheet := ""
		if rules := append(r.CSS(t), extraStylesheets(r)...); len(rules) > 0 {
			stylesheet = layer(components.LayerRecipes, strings.Join(rules, "\n"))
		}
		stylesheet += layer(components.LayerAccessibility, strings.Join(forcedColorsRules(t, r), "\n"))
		stylesheets = append(stylesheets, stylesheet)
	}
	return stylesheets
}

// used collects the recipes and palettes referenced in the tree, sorted by
// name, and reports whether any element style refers to a token.
func used(root *html.Node) (recipes []*Recipe, palettes []Palette, tokens bool) {
	for n := range nodes(root) {
		if n.Type != html.ElementNode {
			continue
		}
		tokens = tokens || refersToToken(n)
		if name := attr(n, scopeAttribute); name != "" {
			if r, ok := RecipeByName(name); ok && !slices.Contains(recipes, r) {
				recipes = append(recipes, r)
			}
		}
		if p := Palette(attr(n, paletteAttribute)); p != "" && !slices.Contains(palettes, p) {
			palettes = append(palettes, p)
		}
	}
	slices.SortFunc(recipes, func(a, b *Recipe) int { return strings.Compare(a.name, b.name) })
	slices.Sort(palettes)
	return recipes, palettes, tokens
}

// styleAttributePrefix starts the attributes in which elements keep their
// styles until the page extracts them into CSS.
const styleAttributePrefix = "data-style-"

// tokenReference is how a style refers to any token.
var tokenReference = "var(" + Token("").Property()

// refersToToken reports whether an element's styles use a token, as in
// BgColor(TokenSurface).
func refersToToken(n *html.Node) bool {
	for _, a := range n.Attr {
		if strings.HasPrefix(a.Key, styleAttributePrefix) && strings.Contains(a.Val, tokenReference) {
			return true
		}
	}
	return false
}

// tokensCSS renders the semantic tokens and the default palette on :root
// and the given palettes on their elements, for light mode and dark mode.
// Dark mode follows the system setting, or the colour scheme the page picks
// with theme.ColorSchemeAttribute.
func tokensCSS(palettes []Palette) string {
	mode := func(dark bool, scope theme.DarkModeScope) string {
		css := scope(":root") + "{" + semanticDeclarations(dark) + paletteDeclarations(DefaultPalette, dark) + "}"
		for _, p := range palettes {
			css += scope(paletteSelector(p)) + "{" + paletteDeclarations(p, dark) + "}"
		}
		return css
	}
	light := func(selector string) string { return selector }
	return theme.ColorSchemeCSS() + mode(false, light) + theme.DarkModeCSS(func(scope theme.DarkModeScope) string {
		return mode(true, scope)
	})
}

// nodes yields root and then every node below it.
func nodes(root *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		if yield(root) {
			for n := range root.Descendants() {
				if !yield(n) {
					return
				}
			}
		}
	}
}
