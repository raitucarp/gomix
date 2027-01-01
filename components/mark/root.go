package mark

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is text marked for its relevance.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a mark element holding children.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Span().Element()
	element.ChangeTagName("mark")
	recipe.Part(element, ui.RootPart)
	ui.SetPalette(element, defaultPalette)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the mark's look.
func (mark *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(mark.element, ui.KeyVariant, string(variant))
	return mark
}

// Palette sets the mark's colours.
func (mark *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(mark.element, palette)
	return mark
}

// Element returns the mark element.
func (mark *RootComponent) Element() *element.HtmlElement { return mark.element }

// Component returns the mark for utility styles.
func (mark *RootComponent) Component() *components.Comp { return &components.Comp{El: mark.element} }
