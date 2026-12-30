package tag

// RootComponent is a tag.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a tag holding its parts: a Label and, around it, a
// StartElement and an EndElement.
func Root(children ...IsComponent) *RootComponent {
	tag := &RootComponent{element: Span().Element()}
	recipe.Part(tag.element, RootPart)
	for _, child := range children {
		tag.element.Children(child.Element())
	}
	return tag
}

// Variant sets the tag's look.
func (tag *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(tag.element, KeyVariant, string(variant))
	return tag
}

// Size sets the tag's size.
func (tag *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(tag.element, KeySize, string(size))
	return tag
}

// Palette sets the tag's colours.
func (tag *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(tag.element, palette)
	return tag
}

// Element returns the tag's element.
func (tag *RootComponent) Element() *HtmlElement { return tag.element }

// Component returns the tag for utility styles.
func (tag *RootComponent) Component() *Comp { return &Comp{El: tag.element} }
