package skeleton

// CircleComponent is a round placeholder, such as for an avatar.
type CircleComponent struct {
	element *HtmlElement
}

// Circle renders a round placeholder, hidden from assistive technology.
func Circle() *CircleComponent {
	element := Div().Element()
	recipe.Part(element, partCircle)
	element.AddAttributeBool("data-loading")
	element.Aria("hidden", "true")
	recipe.Set(element, KeyVariant, recipe.Default(KeyVariant))
	recipe.Set(element, KeySize, string(SizeMd))
	return &CircleComponent{element: element}
}

// Size sets the circle's size.
func (circle *CircleComponent) Size(size Size) *CircleComponent {
	recipe.Set(circle.element, KeySize, string(size))
	return circle
}

// Variant sets how the circle moves.
func (circle *CircleComponent) Variant(variant Variant) *CircleComponent {
	recipe.Set(circle.element, KeyVariant, string(variant))
	return circle
}

// Element returns the circle's element.
func (circle *CircleComponent) Element() *HtmlElement { return circle.element }
