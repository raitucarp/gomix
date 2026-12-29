package checkmark

// RootComponent is a checkmark.
type RootComponent struct {
	element *HtmlElement
}

// Root renders an unchecked checkmark.
func Root() *RootComponent {
	check := GlyphRender(GlyphCheck)
	recipe.Part(check, partCheck)
	indeterminate := GlyphRender(GlyphMinus)
	recipe.Part(indeterminate, partIndeterminate)

	element := Span(check, indeterminate).Element()
	recipe.Part(element, RootPart)
	element.AddAttribute("data-state", stateUnchecked)
	element.Aria("hidden", "true")
	return &RootComponent{element: element}
}

// Checked draws the tick.
func (checkmark *RootComponent) Checked() *RootComponent {
	checkmark.element.AddAttribute("data-state", stateChecked)
	return checkmark
}

// Indeterminate draws a dash, for a box standing for a group that is
// partly checked.
func (checkmark *RootComponent) Indeterminate() *RootComponent {
	checkmark.element.AddAttribute("data-state", stateIndeterminate)
	return checkmark
}

// Disabled dims the checkmark.
func (checkmark *RootComponent) Disabled() *RootComponent {
	checkmark.element.AddAttributeBool("data-disabled")
	return checkmark
}

// Filled gives an unchecked box the page background, for a checkmark on
// a tinted surface.
func (checkmark *RootComponent) Filled() *RootComponent {
	recipe.Set(checkmark.element, keyFilled, "true")
	return checkmark
}

// Variant sets the checkmark's look.
func (checkmark *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(checkmark.element, KeyVariant, string(variant))
	return checkmark
}

// Size sets the checkmark's size.
func (checkmark *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(checkmark.element, KeySize, string(size))
	return checkmark
}

// Palette sets the colours of a checked checkmark.
func (checkmark *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(checkmark.element, palette)
	return checkmark
}

// Element returns the checkmark's element.
func (checkmark *RootComponent) Element() *HtmlElement { return checkmark.element }

// Component returns the checkmark for utility styles.
func (checkmark *RootComponent) Component() *Comp { return &Comp{El: checkmark.element} }
