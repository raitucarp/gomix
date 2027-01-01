package code

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a piece of code within text.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a code element holding children, usually one text node.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Span().Element()
	element.ChangeTagName("code")
	recipe.Part(element, ui.RootPart)
	ui.SetPalette(element, defaultPalette)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the chip's look.
func (code *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(code.element, ui.KeyVariant, string(variant))
	return code
}

// Size sets the chip's size.
func (code *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(code.element, ui.KeySize, string(size))
	return code
}

// Palette sets the chip's colours.
func (code *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(code.element, palette)
	return code
}

// Element returns the code element.
func (code *RootComponent) Element() *element.HtmlElement { return code.element }

// Component returns the code for utility styles.
func (code *RootComponent) Component() *components.Comp { return &components.Comp{El: code.element} }
