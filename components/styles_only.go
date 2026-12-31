package components

import (
	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// stylesOnlyTag is the tag of StylesOnly markup, which Render leaves out.
const stylesOnlyTag = "gomix-styles-only"

// StylesOnly is markup whose styles the page writes, but which is left
// out of the HTML: the component styles of its recipes and the classes of
// its utility styles. It is for markup that reaches the page another way,
// such as the text of a template the browser fills, whose elements the
// page's stylesheet must still cover. The page writes its stylesheet
// before its HTML, so StylesOnly must be in the tree as the page renders.
func StylesOnly(children ...IsComponent) IsComponent {
	holder := element.CreateElementByNode(&html.Node{Type: html.ElementNode, Data: stylesOnlyTag})
	for _, child := range children {
		holder.GetNode().AppendChild(child.Element().GetNode())
	}
	return &Comp{El: holder}
}
