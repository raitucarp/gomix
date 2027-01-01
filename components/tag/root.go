package tag

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a tag.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a tag holding its parts: a Label and, around it, a
// StartElement and an EndElement.
func Root(children ...components.IsComponent) *RootComponent {
	tag := &RootComponent{element: element.Span().Element()}
	recipe.Part(tag.element, ui.RootPart)
	for _, child := range children {
		tag.element.Children(child.Element())
	}
	return tag
}

// Variant sets the tag's look.
func (tag *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(tag.element, ui.KeyVariant, string(variant))
	return tag
}

// Size sets the tag's size.
func (tag *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(tag.element, ui.KeySize, string(size))
	return tag
}

// Palette sets the tag's colours.
func (tag *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(tag.element, palette)
	return tag
}

// Element returns the tag's element.
func (tag *RootComponent) Element() *element.HtmlElement { return tag.element }

// Component returns the tag for utility styles.
func (tag *RootComponent) Component() *components.Comp { return &components.Comp{El: tag.element} }
