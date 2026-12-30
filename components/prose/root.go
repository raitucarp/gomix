package prose

// RootComponent is a block of rich content.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a prose block holding children: plain HTML elements, or
// content parsed from HTML.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Size sets the size of the body text, and with it everything inside.
func (prose *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(prose.element, KeySize, string(size))
	return prose
}

// Palette sets the colour of the links.
func (prose *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(prose.element, palette)
	return prose
}

// Element returns the prose's element.
func (prose *RootComponent) Element() *HtmlElement { return prose.element }

// Component returns the prose for utility styles.
func (prose *RootComponent) Component() *Comp { return &Comp{El: prose.element} }
