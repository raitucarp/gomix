package badge

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a badge.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a badge holding children, such as a label or an icon and a
// label.
func Root(children ...components.IsComponent) *RootComponent {
	badge := &RootComponent{element: element.Span().Element()}
	recipe.Part(badge.element, ui.RootPart)
	for _, child := range children {
		badge.element.Children(child.Element())
	}
	return badge
}

// Variant sets the badge's look.
func (badge *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(badge.element, ui.KeyVariant, string(variant))
	return badge
}

// Size sets the badge's size.
func (badge *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(badge.element, ui.KeySize, string(size))
	return badge
}

// Palette sets the badge's colours.
func (badge *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(badge.element, palette)
	return badge
}

// Element returns the badge's element.
func (badge *RootComponent) Element() *element.HtmlElement { return badge.element }

// Component returns the badge for utility styles.
func (badge *RootComponent) Component() *components.Comp { return &components.Comp{El: badge.element} }
