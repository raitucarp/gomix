package skeleton

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// CircleComponent is a round placeholder, such as for an avatar.
type CircleComponent struct {
	element *element.HtmlElement
}

// Circle renders a round placeholder, hidden from assistive technology.
func Circle() *CircleComponent {
	tag := element.Div().Element()
	recipe.Part(tag, partCircle)
	tag.AddAttributeBool("data-loading")
	tag.AriaHidden(true)
	recipe.Set(tag, ui.KeyVariant, recipe.Default(ui.KeyVariant))
	recipe.Set(tag, ui.KeySize, string(SizeMd))
	return &CircleComponent{element: tag}
}

// Size sets the circle's size.
func (circle *CircleComponent) Size(size Size) *CircleComponent {
	recipe.Set(circle.element, ui.KeySize, string(size))
	return circle
}

// Variant sets how the circle moves.
func (circle *CircleComponent) Variant(variant Variant) *CircleComponent {
	recipe.Set(circle.element, ui.KeyVariant, string(variant))
	return circle
}

// Element returns the circle's element.
func (circle *CircleComponent) Element() *element.HtmlElement { return circle.element }
