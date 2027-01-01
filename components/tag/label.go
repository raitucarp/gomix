package tag

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// LabelComponent is a tag's text, cut to one line when the tag is narrower
// than it.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders a tag's text.
func Label(children ...components.IsComponent) *LabelComponent {
	element := element.Span().Element()
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }
