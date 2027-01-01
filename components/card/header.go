package card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// HeaderComponent is the top of a card: its title and description.
type HeaderComponent struct {
	element *element.HtmlElement
}

// Header renders the top of a card, usually a Title and a Description.
func Header(children ...components.IsComponent) *HeaderComponent {
	element := element.Div().Element()
	recipe.Part(element, partHeader)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &HeaderComponent{element: element}
}

// Element returns the header's element.
func (header *HeaderComponent) Element() *element.HtmlElement { return header.element }
