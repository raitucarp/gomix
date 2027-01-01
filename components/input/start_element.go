package input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// StartElementComponent is content drawn inside the input, at its start.
type StartElementComponent struct {
	element *element.HtmlElement
}

// StartElement renders an icon or short text inside the input, before the
// value; the input's padding makes room for it. Clicks pass through to the
// input unless they land on a button or link.
func StartElement(children ...components.IsComponent) *StartElementComponent {
	element := element.Div().Element()
	recipe.Part(element, partStartElement)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &StartElementComponent{element: element}
}

// Element returns the element's element.
func (start *StartElementComponent) Element() *element.HtmlElement { return start.element }
