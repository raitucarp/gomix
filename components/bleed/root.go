package bleed

// RootComponent is a bleed.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children that can reach past their container's padding.
// Without an option it does not move.
func Root(children ...IsComponent) *RootComponent {
	bleed := &RootComponent{element: Div().Element()}
	recipe.Part(bleed.element, RootPart)
	for _, child := range children {
		bleed.element.Children(child.Element())
	}
	return bleed
}

// Element returns the bleed's element.
func (bleed *RootComponent) Element() *HtmlElement { return bleed.element }

// Component returns the bleed for utility styles.
func (bleed *RootComponent) Component() *Comp { return &Comp{El: bleed.element} }
