package timeline

// RootComponent is a timeline.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a timeline of items, in the order they happened.
func Root(items ...*ItemComponent) *RootComponent {
	timeline := &RootComponent{element: Ol().Element()}
	recipe.Part(timeline.element, RootPart)
	for _, item := range items {
		timeline.element.Children(item.element)
	}
	return timeline
}

// Variant sets the look of the timeline's indicators.
func (timeline *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(timeline.element, KeyVariant, string(variant))
	return timeline
}

// Size sets the timeline's size.
func (timeline *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(timeline.element, KeySize, string(size))
	return timeline
}

// Palette sets the colours of the timeline's indicators.
func (timeline *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(timeline.element, palette)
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
func (timeline *RootComponent) Element() *HtmlElement { return timeline.element }

// Component returns the timeline for utility styles.
func (timeline *RootComponent) Component() *Comp { return &Comp{El: timeline.element} }
