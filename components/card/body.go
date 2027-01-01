package card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// BodyComponent is a card's main content.
type BodyComponent struct {
	element *element.HtmlElement
}

// Body renders a card's main content. It grows to fill the card, so that
// footers of cards in a row line up.
func Body(children ...components.IsComponent) *BodyComponent {
	element := element.Div().Element()
	recipe.Part(element, partBody)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &BodyComponent{element: element}
}

// Element returns the body's element.
func (body *BodyComponent) Element() *element.HtmlElement { return body.element }
