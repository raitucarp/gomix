package button

// RootComponent is a button.
type RootComponent struct {
	element          *HtmlElement
	children         []IsComponent
	startIcon        IsComponent
	endIcon          IsComponent
	buttonType       Type
	href             string
	link             bool
	disabled         bool
	loading          bool
	loadingText      string
	spinnerPlacement SpinnerPlacement
}

// Root renders a button holding children, usually its label.
func Root(children ...IsComponent) *RootComponent {
	button := &RootComponent{
		element:          Button().Element(),
		children:         children,
		buttonType:       TypeButton,
		spinnerPlacement: SpinnerPlacementStart,
	}
	recipe.Part(button.element, RootPart)
	button.render()
	return button
}

// Variant sets the button's look.
func (button *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(button.element, KeyVariant, string(variant))
	return button
}

// Size sets the button's size.
func (button *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(button.element, KeySize, string(size))
	return button
}

// Palette sets the button's colours.
func (button *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(button.element, palette)
	return button
}

// Element returns the button's element.
func (button *RootComponent) Element() *HtmlElement { return button.element }

// Component returns the button for utility styles.
func (button *RootComponent) Component() *Comp { return &Comp{El: button.element} }
