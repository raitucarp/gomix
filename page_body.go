package gomix

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// pageBody is the body of the page theLayout draws. Applying a layout
// reads it as a whole document, whose body holds the page and the
// attributes a layout gave its own body: that body becomes the page's, so
// the page has one body and the forgery check writes its headers once. A
// layout that holds no body is put in a new one.
func pageBody(theLayout components.IsComponent) element.IsElement {
	root := theLayout.Element().GetNode()
	if body := firstBody(root); body != nil {
		if body.Parent != nil {
			body.Parent.RemoveChild(body)
		}
		return element.CreateElementByNode(body)
	}
	return element.Body(theLayout)
}

// firstBody is the first body element at or under root, or nil.
func firstBody(root *html.Node) *html.Node {
	if isBody(root) {
		return root
	}
	for node := range root.Descendants() {
		if isBody(node) {
			return node
		}
	}
	return nil
}

// isBody is whether node is a body element.
func isBody(node *html.Node) bool {
	return node.Type == html.ElementNode && (node.DataAtom == atom.Body || node.Data == "body")
}
