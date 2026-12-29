package blockquote

// RootComponent is a quotation with its attribution.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a quotation holding its parts: an optional Icon, the
// Content and an optional Caption.
func Root(children ...IsComponent) *RootComponent {
	element := Figure().Element()
	recipe.Part(element, RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the quotation's look.
func (quotation *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(quotation.element, KeyVariant, string(variant))
	return quotation
}

// Align sets where the quotation's lines sit.
func (quotation *RootComponent) Align(alignment Alignment) *RootComponent {
	recipe.Set(quotation.element, keyAlign, string(alignment))
	return quotation
}

// Palette sets the colours of the quotation's bar and icon.
func (quotation *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(quotation.element, palette)
	return quotation
}

// Element returns the quotation's element.
func (quotation *RootComponent) Element() *HtmlElement { return quotation.element }

// Component returns the quotation for utility styles.
func (quotation *RootComponent) Component() *Comp { return &Comp{El: quotation.element} }
