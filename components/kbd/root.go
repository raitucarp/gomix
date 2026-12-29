package kbd

// RootComponent is a key the reader presses.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a key holding children, usually its label.
func Root(children ...IsComponent) *RootComponent {
	element := Span().Element()
	element.ChangeTagName("kbd")
	recipe.Part(element, RootPart)
	SetPalette(element, defaultPalette)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Variant sets the key's look.
func (key *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(key.element, KeyVariant, string(variant))
	return key
}

// Size sets the key's size.
func (key *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(key.element, KeySize, string(size))
	return key
}

// Palette sets the key's colours.
func (key *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(key.element, palette)
	return key
}

// Element returns the key's element.
func (key *RootComponent) Element() *HtmlElement { return key.element }

// Component returns the key for utility styles.
func (key *RootComponent) Component() *Comp { return &Comp{El: key.element} }
