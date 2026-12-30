package themescope

import (
	"iter"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

func init() {
	RegisterPageStyler(schemeStyles)
}

// schemeStyles returns, for a page whose scopes force a colour scheme,
// the tokens of that scheme: the semantic tokens and the default palette
// on each scope, and every palette used inside a scope. Each scheme is an
// @scope block that stops at scopes of the other scheme, so the innermost
// scope wins when they nest. The rules sit in the tokens layer, after the
// tokens components/ui writes, so they override them. Inside an @scope
// block a bare selector matches only below the scope, so each palette is
// also written for the scope itself: a scope that sets both a scheme and
// a palette keeps its palette instead of the default.
func schemeStyles(theme *Theme, root *html.Node) string {
	schemes, palettes := scopesIn(root)
	if len(schemes) == 0 {
		return ""
	}
	var blocks strings.Builder
	for _, scheme := range schemes {
		rules := Rules(theme, ":scope", append([]ApplyProp{schemeProperty(scheme)}, SchemeTokens(scheme.dark())...)...)
		for _, palette := range palettes {
			tokens := PaletteTokens(palette, scheme.dark())
			rules = append(rules, Rules(theme, ":scope"+paletteSelector(palette), tokens...)...)
			rules = append(rules, Rules(theme, paletteSelector(palette), tokens...)...)
		}
		blocks.WriteString(scopeBlock(scopeSelector(scheme), scopeSelector(scheme.other()), strings.Join(rules, "")))
	}
	return layerBlock(LayerTokens, blocks.String())
}

// scopesIn returns the schemes the page's scopes force and the palettes
// used inside them, each sorted.
func scopesIn(root *html.Node) (schemes []ColorScheme, palettes []Palette) {
	for node := range nodesOf(root) {
		scheme := ColorScheme(attributeOf(node, "data-"+string(keyColorScheme)))
		if attributeOf(node, "data-scope") != recipe.Name() || scheme == "" {
			continue
		}
		if !slices.Contains(schemes, scheme) {
			schemes = append(schemes, scheme)
		}
		for inside := range nodesOf(node) {
			if palette := Palette(attributeOf(inside, PaletteAttribute)); palette != "" && !slices.Contains(palettes, palette) {
				palettes = append(palettes, palette)
			}
		}
	}
	slices.Sort(schemes)
	slices.Sort(palettes)
	return schemes, palettes
}

// schemeProperty is the color-scheme declaration of a scheme, which makes
// native controls and scrollbars draw in it.
func schemeProperty(scheme ColorScheme) ApplyProp {
	if scheme.dark() {
		return SchemeDark()
	}
	return SchemeLight()
}

// scopeSelector selects the scopes that force scheme.
func scopeSelector(scheme ColorScheme) string {
	return "." + recipe.ClassOf(RootPart) + `[data-` + string(keyColorScheme) + `="` + string(scheme) + `"]`
}

// paletteSelector selects the elements that set palette.
func paletteSelector(palette Palette) string {
	return "[" + PaletteAttribute + `="` + strings.ReplaceAll(string(palette), `"`, `\"`) + `"]`
}

// scopeBlock wraps rules in an @scope block from root down to, and not
// including, limit.
func scopeBlock(root string, limit string, rules string) string {
	return "@scope (" + root + ") to (" + limit + "){" + rules + "}"
}

// layerBlock wraps css in a cascade layer block.
func layerBlock(layer string, css string) string {
	return "@layer " + layer + "{" + css + "}"
}

// nodesOf yields the element nodes of the tree under root, root first.
func nodesOf(root *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		if root.Type == html.ElementNode && !yield(root) {
			return
		}
		for node := range root.Descendants() {
			if node.Type == html.ElementNode && !yield(node) {
				return
			}
		}
	}
}

// attributeOf returns the value of an attribute of node, or "".
func attributeOf(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}
