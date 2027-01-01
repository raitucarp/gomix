package tag

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// StartElementComponent is what a tag shows before its label, such as an
// icon or an avatar.
type StartElementComponent struct {
	element *element.HtmlElement
}

// StartElement renders what a tag shows before its label.
func StartElement(children ...components.IsComponent) *StartElementComponent {
	element := element.Span().Element()
	recipe.Part(element, partStartElement)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &StartElementComponent{element: element}
}

// Element returns the start element's element.
func (start *StartElementComponent) Element() *element.HtmlElement { return start.element }
