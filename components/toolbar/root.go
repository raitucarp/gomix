package toolbar

// RootComponent is a toolbar.
type RootComponent struct {
	element     *HtmlElement
	separators  []*HtmlElement
	orientation Orientation
}

// Root renders a horizontal toolbar of controls.
func Root(children ...IsComponent) *RootComponent {
	toolbar := &RootComponent{element: Div().Element(), orientation: OrientationHorizontal}
	recipe.Part(toolbar.element, RootPart)
	toolbar.element.Role("toolbar")
	for _, child := range children {
		toolbar.element.Children(child.Element())
		toolbar.separators = append(toolbar.separators, separatorsIn(child)...)
	}
	toolbar.focusGroup()
	toolbar.orientSeparators()
	return toolbar
}

// separatorsIn returns the separators a child is or holds.
func separatorsIn(child IsComponent) []*HtmlElement {
	switch part := child.(type) {
	case *SeparatorComponent:
		return []*HtmlElement{part.element}
	case *GroupComponent:
		return part.separators
	}
	return nil
}

// focusGroup makes the toolbar one Tab stop whose arrow keys follow its
// orientation, stopping at the ends as Open UI's toolbar does.
func (toolbar *RootComponent) focusGroup() {
	RovingFocus(toolbar.element, RovingOptions{Orientation: toolbar.orientation, NoLoop: true, NoTypeahead: true})
}

// orientSeparators makes each separator run across the toolbar.
func (toolbar *RootComponent) orientSeparators() {
	across := OrientationVertical
	if toolbar.orientation == OrientationVertical {
		across = OrientationHorizontal
	}
	for _, separator := range toolbar.separators {
		separator.Aria("orientation", string(across))
	}
}

// Label names the toolbar for assistive technology, as in "Formatting".
func (toolbar *RootComponent) Label(label string) *RootComponent {
	toolbar.element.Aria("label", label)
	return toolbar
}

// Orientation lays the controls out in a row (the default) or a column;
// the arrow keys follow.
func (toolbar *RootComponent) Orientation(orientation Orientation) *RootComponent {
	toolbar.orientation = orientation
	recipe.Set(toolbar.element, KeyOrientation, string(orientation))
	toolbar.element.Aria("orientation", string(orientation))
	toolbar.focusGroup()
	toolbar.orientSeparators()
	return toolbar
}

// Variant sets the toolbar's look.
func (toolbar *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(toolbar.element, KeyVariant, string(variant))
	return toolbar
}

// Size sets the height of the toolbar's controls.
func (toolbar *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(toolbar.element, KeySize, string(size))
	return toolbar
}

// Palette sets the colours of the focus ring and pressed controls.
func (toolbar *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(toolbar.element, palette)
	return toolbar
}

// Element returns the toolbar's element.
func (toolbar *RootComponent) Element() *HtmlElement { return toolbar.element }

// Component returns the toolbar for utility styles.
func (toolbar *RootComponent) Component() *Comp { return &Comp{El: toolbar.element} }
