package components

import (
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// Uses reports whether root, or an element under it, has the attribute.
// Addons call it from a PageStyler to load a library only on the pages
// that need it.
func Uses(root *html.Node, attribute string) bool {
	if hasAttribute(root, attribute) {
		return true
	}
	for node := range root.Descendants() {
		if hasAttribute(node, attribute) {
			return true
		}
	}
	return false
}

// AppendToPage adds elements at the end of the page root a PageStyler
// receives, after everything else the page renders: stylesheet links and
// scripts an addon needs on that page alone. A stylesheet link is valid in
// the body, and scripts there run once the content before them is parsed.
func AppendToPage(root *html.Node, elements ...element.IsElement) {
	for _, appended := range elements {
		root.AppendChild(appended.Element().GetNode())
	}
}

// PrependToPage adds elements at the start of the page root, before
// everything else it renders: an import map, which must come before the
// first module script that uses it.
func PrependToPage(root *html.Node, elements ...element.IsElement) {
	for index := len(elements) - 1; index >= 0; index-- {
		root.InsertBefore(elements[index].Element().GetNode(), root.FirstChild)
	}
}

func hasAttribute(node *html.Node, attribute string) bool {
	if node.Type != html.ElementNode {
		return false
	}
	for _, candidate := range node.Attr {
		if candidate.Key == attribute {
			return true
		}
	}
	return false
}
