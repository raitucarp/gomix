package visuallyhidden

// RootComponent is content hidden from sight but read by assistive
// technology.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children in a span that is hidden from sight.
func Root(children ...IsComponent) *RootComponent {
	element := Span().Element()
	for _, child := range children {
		element.Children(child.Element())
	}
	return Of(Comp{El: element})
}

// Of hides component itself from sight, without a wrapping span: a native
// checkbox drawn by its label, for example, stays focusable and announced.
func Of(component IsComponent) *RootComponent {
	element := component.Element()
	recipe.Part(element, RootPart)
	return &RootComponent{element: element}
}

// Focusable shows the element while it, or anything inside it, has focus,
// as a skip link does.
func (hidden *RootComponent) Focusable() *RootComponent {
	recipe.Set(hidden.element, keyFocusable, "true")
	return hidden
}

// Element returns the hidden element.
func (hidden *RootComponent) Element() *HtmlElement { return hidden.element }

// Component returns the hidden element for utility styles.
func (hidden *RootComponent) Component() *Comp { return &Comp{El: hidden.element} }
