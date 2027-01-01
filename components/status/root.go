package status

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a status.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a dot followed by children, the status's label.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	indicator := element.Span().Element()
	recipe.Part(indicator, partIndicator)
	indicator.Aria("hidden", "true")
	theElement.Children(indicator)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return &RootComponent{element: theElement}
}

// Size sets the size of the dot and the label.
func (status *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(status.element, ui.KeySize, string(size))
	return status
}

// Palette sets the colour of the dot.
func (status *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(status.element, palette)
	return status
}

// Element returns the status's element.
func (status *RootComponent) Element() *element.HtmlElement { return status.element }

// Component returns the status for utility styles.
func (status *RootComponent) Component() *components.Comp {
	return &components.Comp{El: status.element}
}
