package radiomark

// RootComponent is a radiomark.
type RootComponent struct {
	element *HtmlElement
}

// Root renders an unchecked radiomark.
func Root() *RootComponent {
	dot := Span().Element()
	recipe.Part(dot, partDot)

	element := Span(dot).Element()
	recipe.Part(element, RootPart)
	element.AddAttribute("data-state", stateUnchecked)
	element.Aria("hidden", "true")
	return &RootComponent{element: element}
}

// Checked draws the dot.
func (radiomark *RootComponent) Checked() *RootComponent {
	radiomark.element.AddAttribute("data-state", stateChecked)
	return radiomark
}

// Disabled dims the radiomark.
func (radiomark *RootComponent) Disabled() *RootComponent {
	radiomark.element.AddAttributeBool("data-disabled")
	return radiomark
}

// Filled gives an unchecked circle the page background, for a radiomark
// on a tinted surface.
func (radiomark *RootComponent) Filled() *RootComponent {
	recipe.Set(radiomark.element, keyFilled, "true")
	return radiomark
}

// Variant sets the radiomark's look.
func (radiomark *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(radiomark.element, KeyVariant, string(variant))
	return radiomark
}

// Size sets the radiomark's size.
func (radiomark *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(radiomark.element, KeySize, string(size))
	return radiomark
}

// Palette sets the colours of a checked radiomark.
func (radiomark *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(radiomark.element, palette)
	return radiomark
}

// Element returns the radiomark's element.
func (radiomark *RootComponent) Element() *HtmlElement { return radiomark.element }

// Component returns the radiomark for utility styles.
func (radiomark *RootComponent) Component() *Comp { return &Comp{El: radiomark.element} }
