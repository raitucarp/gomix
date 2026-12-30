package components

import (
	"golang.org/x/net/html"
)

// removeFragment replaces every fragment below and at n by its children,
// which inherit the fragment's attributes (see inheritAttributes).
func removeFragment(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		// Removing a fragment clears its sibling links: read the next node first.
		next := c.NextSibling
		removeFragment(c)
		c = next
	}

	if n.Type == html.ElementNode && n.Data == "fragment" {
		parent := n.Parent
		if parent == nil {
			return
		}

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.ElementNode {
				inheritAttributes(child, n.Attr)
			}
		}

		for child := n.FirstChild; child != nil; {
			next := child.NextSibling
			n.RemoveChild(child)
			parent.InsertBefore(child, n)
			child = next
		}

		parent.RemoveChild(n)
	}
}
