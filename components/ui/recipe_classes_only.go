package ui

import "golang.org/x/net/html"

// RecipeClassesOnly marks a recipe whose parts its styles and scripts find
// by class alone. A page reads the parts' data-scope and data-part
// attributes to choose its stylesheets, and then drops them, so a part
// repeated many times, such as an icon, carries only its class.
func RecipeClassesOnly() RecipeOption {
	return func(r *Recipe) { r.classesOnly = true }
}

// dropPartAttributes removes the data-scope and data-part attributes of
// the parts of recipes that are found by class alone.
func dropPartAttributes(root *html.Node) {
	for n := range nodes(root) {
		if n.Type != html.ElementNode {
			continue
		}
		if r, ok := RecipeByName(attr(n, scopeAttribute)); ok && r.classesOnly {
			kept := n.Attr[:0]
			for _, a := range n.Attr {
				if a.Key != scopeAttribute && a.Key != partAttribute {
					kept = append(kept, a)
				}
			}
			n.Attr = kept
		}
	}
}
