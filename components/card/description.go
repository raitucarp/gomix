package card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is the short text under a card's title.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders the short text under a card's title.
func Description(children ...components.IsComponent) *DescriptionComponent {
	element := element.P().Element()
	recipe.Part(element, partDescription)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }
