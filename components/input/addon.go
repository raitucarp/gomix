package input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// AddonComponent is a box attached to the side of an input, such as a
// unit, a currency or the start of an address.
type AddonComponent struct {
	element *element.HtmlElement
}

// Addon renders a box attached to the input: before it when given before
// the input in a Group, after it when given after.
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
