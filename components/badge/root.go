package badge

// RootComponent is a badge.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a badge holding children, such as a label or an icon and a
// label.
func Root(children ...IsComponent) *RootComponent {
	badge := &RootComponent{element: Span().Element()}
	recipe.Part(badge.element, RootPart)
	for _, child := range children {
		badge.element.Children(child.Element())
	}
	return badge
}

// Variant sets the badge's look.
func (badge *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(badge.element, KeyVariant, string(variant))
	return badge
}

// Size sets the badge's size.
func (badge *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(badge.element, KeySize, string(size))
	return badge
}

// Palette sets the badge's colours.
func (badge *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(badge.element, palette)
	return badge
}

// Element returns the badge's element.
func (badge *RootComponent) Element() *HtmlElement { return badge.element }

// Component returns the badge for utility styles.
func (badge *RootComponent) Component() *Comp { return &Comp{El: badge.element} }
