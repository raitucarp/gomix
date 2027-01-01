package prose

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a block of rich content.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a prose block holding children: plain HTML elements, or
// content parsed from HTML.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Div().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Size sets the size of the body text, and with it everything inside.
func (prose *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(prose.element, ui.KeySize, string(size))
	return prose
}

// Palette sets the colour of the links.
func (prose *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(prose.element, palette)
	return prose
}

// Element returns the prose's element.
func (prose *RootComponent) Element() *element.HtmlElement { return prose.element }

// Component returns the prose for utility styles.
func (prose *RootComponent) Component() *components.Comp { return &components.Comp{El: prose.element} }
