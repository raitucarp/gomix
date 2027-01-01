package checkbox_card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// AddonComponent is a footer under a card's main content.
type AddonComponent struct {
	element *element.HtmlElement
}

// Addon renders a footer across the bottom of the card, such as a price or
// a note.
func Addon(children ...components.IsComponent) *AddonComponent {
	element := element.Div().Element()
	recipe.Part(element, partAddon)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &AddonComponent{element: element}
}

// Element returns the addon's element.
func (addon *AddonComponent) Element() *element.HtmlElement { return addon.element }
