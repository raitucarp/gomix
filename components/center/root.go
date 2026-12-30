package center

// keyInline is the variant key of an inline center.
const keyInline VariantKey = "inline"

// RootComponent is a center.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children centred horizontally and vertically.
func Root(children ...IsComponent) *RootComponent {
	center := &RootComponent{element: Div().Element()}
	recipe.Part(center.element, RootPart)
	for _, child := range children {
		center.element.Children(child.Element())
	}
	return center
}

// Inline makes the center flow inside a line of text, as wide as its
// children. It renders a span, which a paragraph may hold, so give it
// text and other inline children only.
func (center *RootComponent) Inline() *RootComponent {
	center.element.ChangeTagName("span")
	recipe.Set(center.element, keyInline, "true")
	return center
}

// Square gives the center equal width and height, in spacing units.
func (center *RootComponent) Square(units int) *RootComponent {
	center.element.Style(Size(units), FlexNone())
	return center
}

// Circle makes the center a circle of the given diameter, in spacing
// units.
func (center *RootComponent) Circle(units int) *RootComponent {
	center.element.Style(Size(units), FlexNone(), RoundedFull())
	return center
}

// Element returns the center's element.
func (center *RootComponent) Element() *HtmlElement { return center.element }

// Component returns the center for utility styles.
func (center *RootComponent) Component() *Comp { return &Comp{El: center.element} }
