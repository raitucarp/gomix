package components

import (
	"bytes"

	"golang.org/x/net/html"
)

// Render returns the component as HTML. Each fragment is replaced by its
// children, which take the fragment's attributes, and slots and StylesOnly
// markup are left out.
//
// Render changes the component's tree in place, as page rendering does
// anyway, rather than rendering it, parsing the result and rendering that:
// the round trip cost as much as the rest of a page, and the parser rebuilt
// markup it does not know, such as rich content in a select.
func Render(c IsComponent) string {
	root := c.Element().GetNode()
	removeFragment(root)
	removeLeftOut(root)

	var buffer bytes.Buffer
	for _, node := range rendered(root) {
		html.Render(&buffer, node)
	}
	return buffer.String()
}

// removeLeftOut takes every slot element and all StylesOnly markup out of
// the tree below root.
func removeLeftOut(root *html.Node) {
	var leftOut []*html.Node
	for node := range root.Descendants() {
		if node.Type == html.ElementNode && (node.Data == "slot" || node.Data == stylesOnlyTag) {
			leftOut = append(leftOut, node)
		}
	}
	for _, node := range leftOut {
		if node.Parent != nil {
			node.Parent.RemoveChild(node)
		}
	}
}

// rendered returns the nodes that stand for root: root itself, or, for a
// fragment with no parent to take its children, those children with the
// fragment's attributes.
func rendered(root *html.Node) []*html.Node {
	if root.Type != html.ElementNode || root.Data != "fragment" {
		return []*html.Node{root}
	}
	var children []*html.Node
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode {
			inheritAttributes(child, root.Attr)
		}
		children = append(children, child)
	}
	return children
}
