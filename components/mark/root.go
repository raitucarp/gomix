package mark

// RootComponent is text marked for its relevance.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a mark element holding children.
func Root(children ...IsComponent) *RootComponent {
	element := Span().Element()
	element.ChangeTagName("mark")
	recipe.Part(element, RootPart)
	SetPalette(element, defaultPalette)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the mark's look.
func (mark *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(mark.element, KeyVariant, string(variant))
	return mark
}

// Palette sets the mark's colours.
func (mark *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(mark.element, palette)
	return mark
}

// Element returns the mark element.
func (mark *RootComponent) Element() *HtmlElement { return mark.element }

// Component returns the mark for utility styles.
func (mark *RootComponent) Component() *Comp { return &Comp{El: mark.element} }
