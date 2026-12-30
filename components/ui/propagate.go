package ui

import "golang.org/x/net/html"

// propagateVariants copies the variant attributes of every recipe root in
// the tree to the parts of the same component instance, so that variant
// rules select each part by its own attributes. A nested instance of the
// same component keeps its own values. The attributes are written in the
// recipe's key order, so a page renders the same bytes on every build.
func propagateVariants(n *html.Node) {
	if n.Type == html.ElementNode && attr(n, partAttribute) == RootPart {
		if r, ok := RecipeByName(attr(n, scopeAttribute)); ok {
			var values []html.Attribute
			for _, key := range r.keys {
				if value, ok := lookup(n, key.attribute()); ok {
					values = append(values, html.Attribute{Key: key.attribute(), Val: value})
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				copyToParts(c, r.name, values)
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		propagateVariants(c)
	}
}

// copyToParts sets values, in order, on the parts of component name below
// n that lack them, without entering another root of the same component.
func copyToParts(n *html.Node, name string, values []html.Attribute) {
	if n.Type == html.ElementNode && attr(n, scopeAttribute) == name {
		if attr(n, partAttribute) == RootPart {
			return
		}
		for _, value := range values {
			if _, ok := lookup(n, value.Key); !ok {
				n.Attr = append(n.Attr, value)
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		copyToParts(c, name, values)
	}
}

func lookup(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func attr(n *html.Node, key string) string {
	v, _ := lookup(n, key)
	return v
}
