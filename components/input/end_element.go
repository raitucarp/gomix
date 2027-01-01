package input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// EndElementComponent is content drawn inside the input, at its end.
type EndElementComponent struct {
	element *element.HtmlElement
}

// EndElement renders an icon, text or button inside the input, after the
// value; the input's padding makes room for it. Clicks pass through to the
// input unless they land on a button or link.
func EndElement(children ...components.IsComponent) *EndElementComponent {
	element := element.Div().Element()
	recipe.Part(element, partEndElement)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &EndElementComponent{element: element}
}

// Element returns the element's element.
func (end *EndElementComponent) Element() *element.HtmlElement { return end.element }
