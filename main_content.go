package gomix

import (
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// mainContent is the page's main content, the first main element under
// root, or nil when it has none. What lies outside it, such as the header,
// the navigation and the footer, is the frame pages of a site share; what
// lies inside is the page's own.
func mainContent(root *html.Node) *html.Node {
	for node := range root.Descendants() {
		if isElement(node, atom.Main) {
			return node
		}
	}
	return nil
}

// within reports whether node is ancestor or lies under it.
func within(node *html.Node, ancestor *html.Node) bool {
	for ; node != nil; node = node.Parent {
		if node == ancestor {
			return true
		}
	}
	return false
}

// isElement reports whether node is an element named name.
func isElement(node *html.Node, name atom.Atom) bool {
	return node.Type == html.ElementNode && node.Data == name.String()
}
