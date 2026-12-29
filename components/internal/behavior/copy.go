package behavior

import (
	"slices"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// DetachedCopy returns a deep copy of an element and its descendants,
// outside any tree, for a component that renders the same content twice,
// such as a marquee's seamless loop. The copy has no id attributes, which
// must stay unique on the page.
func DetachedCopy(original *element.HtmlElement) *element.HtmlElement {
	copied := element.Span().Element()
	copyNode(copied.GetNode(), original.GetNode())
	return copied
}

// copyNode makes target a copy of source, without its place in a tree,
// and appends copies of source's children to it.
func copyNode(target, source *html.Node) {
	target.Type, target.DataAtom, target.Data, target.Namespace = source.Type, source.DataAtom, source.Data, source.Namespace
	target.Attr = slices.DeleteFunc(slices.Clone(source.Attr), func(attribute html.Attribute) bool {
		return attribute.Key == "id"
	})
	for child := source.FirstChild; child != nil; child = child.NextSibling {
		childCopy := &html.Node{}
		copyNode(childCopy, child)
		target.AppendChild(childCopy)
	}
}
