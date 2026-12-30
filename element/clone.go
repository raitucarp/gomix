package element

import (
	"maps"

	"golang.org/x/net/html"
)

// Clone returns a deep copy of the element, its attributes, children and
// styles included, that can be placed in another tree: a node belongs to
// one tree at a time, so an element shared between pages is cloned for
// each.
func (e *HtmlElement) Clone() *HtmlElement {
	return &HtmlElement{
		node:          cloneNode(e.node),
		theme:         e.theme,
		style:         maps.Clone(e.style),
		prefClassName: e.prefClassName,
		prefixCss:     e.prefixCss,
	}
}

// cloneNode copies a node and everything under it, without its parent and
// siblings.
func cloneNode(node *html.Node) *html.Node {
	if node == nil {
		return nil
	}
	clone := &html.Node{
		Type:      node.Type,
		DataAtom:  node.DataAtom,
		Data:      node.Data,
		Namespace: node.Namespace,
		Attr:      append([]html.Attribute{}, node.Attr...),
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		clone.AppendChild(cloneNode(child))
	}
	return clone
}
