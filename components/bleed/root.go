package bleed

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a bleed.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders children that can reach past their container's padding.
// Without an option it does not move.
func Root(children ...components.IsComponent) *RootComponent {
	bleed := &RootComponent{element: element.Div().Element()}
	recipe.Part(bleed.element, ui.RootPart)
	for _, child := range children {
		bleed.element.Children(child.Element())
	}
	return bleed
}

// Element returns the bleed's element.
func (bleed *RootComponent) Element() *element.HtmlElement { return bleed.element }

// Component returns the bleed for utility styles.
func (bleed *RootComponent) Component() *components.Comp { return &components.Comp{El: bleed.element} }
