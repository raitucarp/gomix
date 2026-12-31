package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// RendersWhen puts the component's children on the page while test is
// true and takes them off while it is false. The component itself stays,
// as the place they go. Use it for content that is heavy, or that must
// not run while it is away; ShowsWhen, which hides, keeps focus and typed
// text and is the advised default.
//
// The children are kept in an inert template element, the component's
// first child, and morphed in and out, so hyperscript starts their
// scripts as they come back. The server leaves them out when it knows
// test starts false: a flag, its Not, a choice's Is or a list's IsEmpty.
func (reactions *Reactions) RendersWhen(test hyperscript.Expression) *Reactions {
	holder := reactions.Element().GetNode()
	children := takeChildren(holder)
	kept := element.Template()
	holder.AppendChild(kept.Element().GetNode())
	for _, child := range children {
		if !startsFalse(test) {
			holder.AppendChild(element.CreateElementByNode(child).Clone().GetNode())
		}
		kept.Element().GetNode().AppendChild(child)
	}
	template := hyperscript.Element(kept)
	withKept := template.Property(hyperscript.PropertyOuterHtml).Plus(template.Property(hyperscript.PropertyInnerHtml))
	return reactions.Follows(hyperscript.If(test, hyperscript.Morph(hyperscript.Me(), withKept)).
		Else(hyperscript.Morph(hyperscript.Me(), template.Property(hyperscript.PropertyOuterHtml))))
}

// takeChildren takes every child out of node and returns them, in order.
func takeChildren(node *html.Node) []*html.Node {
	var children []*html.Node
	for child := node.FirstChild; child != nil; {
		next := child.NextSibling
		node.RemoveChild(child)
		children = append(children, child)
		child = next
	}
	return children
}
