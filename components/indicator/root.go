package indicator

// RootComponent is an indicator.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children pinned to the top end corner of the nearest
// positioned ancestor, centred on the corner.
func Root(children ...IsComponent) *RootComponent {
	indicator := &RootComponent{element: Div().Element()}
	recipe.Part(indicator.element, RootPart)
	for _, child := range children {
		indicator.element.Children(child.Element())
	}
	return indicator
}

// Placement sets the corner or edge the indicator is pinned to.
func (indicator *RootComponent) Placement(placement Placement) *RootComponent {
	recipe.Set(indicator.element, keyPlacement, string(placement))
	return indicator
}

// Offset moves the indicator towards the middle of its parent by a number of
// spacing units on both axes, as for a badge on a round avatar.
func (indicator *RootComponent) Offset(units int) *RootComponent {
	indicator.element.Style(Mx(units), My(units))
	return indicator
}

// OffsetX moves the indicator towards the middle horizontally, in spacing
// units.
func (indicator *RootComponent) OffsetX(units int) *RootComponent {
	indicator.element.Style(Mx(units))
	return indicator
}

// OffsetY moves the indicator towards the middle vertically, in spacing
// units.
func (indicator *RootComponent) OffsetY(units int) *RootComponent {
	indicator.element.Style(My(units))
	return indicator
}

// Element returns the indicator's element.
func (indicator *RootComponent) Element() *HtmlElement { return indicator.element }

// Component returns the indicator for utility styles.
func (indicator *RootComponent) Component() *Comp { return &Comp{El: indicator.element} }
