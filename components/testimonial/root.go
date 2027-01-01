package testimonial

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a testimonial.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a testimonial of parts: a Quote and an Author, or any
// other content, such as a Rating.
func Root(parts ...components.IsComponent) *RootComponent {
	return &RootComponent{element: part(element.Figure().Element(), ui.RootPart, parts)}
}

// Variant sets the testimonial's look.
func (testimonial *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(testimonial.element, ui.KeyVariant, string(variant))
	return testimonial
}

// Element returns the testimonial's element.
func (testimonial *RootComponent) Element() *element.HtmlElement { return testimonial.element }

// Component returns the testimonial for utility styles.
func (testimonial *RootComponent) Component() *components.Comp {
	return &components.Comp{El: testimonial.element}
}

// part renders children inside element, marked as name.
func part(theElement *element.HtmlElement, name string, children []components.IsComponent) *element.HtmlElement {
	recipe.Part(theElement, name)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return theElement
}
