package timeline

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a timeline.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a timeline of items, in the order they happened.
func Root(items ...*ItemComponent) *RootComponent {
	timeline := &RootComponent{element: element.Ol().Element()}
	recipe.Part(timeline.element, ui.RootPart)
	for _, item := range items {
		timeline.element.Children(item.element)
	}
	return timeline
}

// Variant sets the look of the timeline's indicators.
func (timeline *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(timeline.element, ui.KeyVariant, string(variant))
	return timeline
}

// Size sets the timeline's size.
func (timeline *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(timeline.element, ui.KeySize, string(size))
	return timeline
}

// Palette sets the colours of the timeline's indicators.
func (timeline *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(timeline.element, palette)
	return timeline
}

// Alternating puts the content of every other item before the line, so
// items alternate sides down a centred line.
func (timeline *RootComponent) Alternating() *RootComponent {
	recipe.Set(timeline.element, keyAlternating, on)
	return timeline
}

// ShowLastSeparator continues the line below the last item, for a
// timeline that goes on.
func (timeline *RootComponent) ShowLastSeparator() *RootComponent {
	recipe.Set(timeline.element, keyShowLastSeparator, on)
	return timeline
}

// Element returns the timeline's element.
func (timeline *RootComponent) Element() *element.HtmlElement { return timeline.element }

// Component returns the timeline for utility styles.
func (timeline *RootComponent) Component() *components.Comp {
	return &components.Comp{El: timeline.element}
}
