package float

// RootComponent is a float.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children pinned to the top end corner of the nearest
// positioned ancestor, centred on the corner.
func Root(children ...IsComponent) *RootComponent {
	float := &RootComponent{element: Div().Element()}
	recipe.Part(float.element, RootPart)
	for _, child := range children {
		float.element.Children(child.Element())
	}
	return float
}

// Placement sets the corner or edge the float is pinned to.
func (float *RootComponent) Placement(placement Placement) *RootComponent {
	recipe.Set(float.element, keyPlacement, string(placement))
	return float
}

// Offset moves the float towards the middle of its parent by a number of
// spacing units on both axes, as for a badge on a round avatar.
func (float *RootComponent) Offset(units int) *RootComponent {
	float.element.Style(Mx(units), My(units))
	return float
}

// OffsetX moves the float towards the middle horizontally, in spacing
// units.
func (float *RootComponent) OffsetX(units int) *RootComponent {
	float.element.Style(Mx(units))
	return float
}

// OffsetY moves the float towards the middle vertically, in spacing
// units.
func (float *RootComponent) OffsetY(units int) *RootComponent {
	float.element.Style(My(units))
	return float
}

// Element returns the float's element.
func (float *RootComponent) Element() *HtmlElement { return float.element }

// Component returns the float for utility styles.
func (float *RootComponent) Component() *Comp { return &Comp{El: float.element} }
