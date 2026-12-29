package absolute_center

// RootComponent is an absolute center.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children in the middle of the nearest positioned ancestor.
func Root(children ...IsComponent) *RootComponent {
	center := &RootComponent{element: Div().Element()}
	recipe.Part(center.element, RootPart)
	for _, child := range children {
		center.element.Children(child.Element())
	}
	return center
}

// Axis chooses the direction to centre along.
func (center *RootComponent) Axis(axis Axis) *RootComponent {
	recipe.Set(center.element, keyAxis, string(axis))
	return center
}

// Element returns the absolute center's element.
func (center *RootComponent) Element() *HtmlElement { return center.element }

// Component returns the absolute center for utility styles.
func (center *RootComponent) Component() *Comp { return &Comp{El: center.element} }
