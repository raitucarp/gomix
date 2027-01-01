package kbd

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a key the reader presses.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a key holding children, usually its label.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Span().Element()
	element.ChangeTagName("kbd")
	recipe.Part(element, ui.RootPart)
	ui.SetPalette(element, defaultPalette)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the key's look.
func (key *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(key.element, ui.KeyVariant, string(variant))
	return key
}

// Size sets the key's size.
func (key *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(key.element, ui.KeySize, string(size))
	return key
}

// Palette sets the key's colours.
func (key *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(key.element, palette)
	return key
}

// Element returns the key's element.
func (key *RootComponent) Element() *element.HtmlElement { return key.element }

// Component returns the key for utility styles.
func (key *RootComponent) Component() *components.Comp { return &components.Comp{El: key.element} }
