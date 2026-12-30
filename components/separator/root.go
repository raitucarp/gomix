package separator

// RootComponent is a separator.
type RootComponent struct {
	element     *HtmlElement
	orientation Orientation
	labelled    bool
}

// Root renders a horizontal separator line.
func Root() *RootComponent {
	separator := &RootComponent{element: Hr().Element(), orientation: OrientationHorizontal}
	recipe.Part(separator.element, RootPart)
	return separator
}

// Variant sets the line style.
func (separator *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(separator.element, KeyVariant, string(variant))
	return separator
}

// Size sets the thickness of the line.
func (separator *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(separator.element, KeySize, string(size))
	return separator
}

// Orientation sets the direction of the line. A vertical separator
// stretches to the height of the row it sits in.
func (separator *RootComponent) Orientation(orientation Orientation) *RootComponent {
	separator.orientation = orientation
	recipe.Set(separator.element, KeyOrientation, string(orientation))
	separator.describeOrientation()
	return separator
}

// describeOrientation tells assistive technology that a plain separator
// is vertical; hr is horizontal unless told otherwise.
func (separator *RootComponent) describeOrientation() {
	if separator.orientation == OrientationVertical && !separator.labelled {
		separator.element.Aria("orientation", "vertical")
	} else {
		separator.element.RemoveAttribute("aria-orientation")
	}
}

// Element returns the separator's element.
func (separator *RootComponent) Element() *HtmlElement { return separator.element }

// Component returns the separator for utility styles.
func (separator *RootComponent) Component() *Comp { return &Comp{El: separator.element} }
