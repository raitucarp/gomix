package status

// RootComponent is a status.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a dot followed by children, the status's label.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)
	indicator := Span().Element()
	recipe.Part(indicator, partIndicator)
	indicator.Aria("hidden", "true")
	element.Children(indicator)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Size sets the size of the dot and the label.
func (status *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(status.element, KeySize, string(size))
	return status
}

// Palette sets the colour of the dot.
func (status *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(status.element, palette)
	return status
}

// Element returns the status's element.
func (status *RootComponent) Element() *HtmlElement { return status.element }

// Component returns the status for utility styles.
func (status *RootComponent) Component() *Comp { return &Comp{El: status.element} }
