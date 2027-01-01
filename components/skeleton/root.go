package skeleton

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a placeholder box, or the content it stands in for.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a loading placeholder. With children it takes their size
// and hides them until Loading(false); without, give it a size with
// utilities, such as Element().Style(H(32)).
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Div().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	skeleton := &RootComponent{element: element}
	return skeleton.Loading(true)
}

// Loading shows the placeholder while loading is true, and the content
// once it is false.
func (skeleton *RootComponent) Loading(loading bool) *RootComponent {
	if loading {
		skeleton.element.AddAttributeBool("data-loading")
		skeleton.element.Aria("busy", "true")
	} else {
		skeleton.element.RemoveAttribute("data-loading")
		skeleton.element.RemoveAttribute("aria-busy")
	}
	return skeleton
}

// Variant sets how the placeholder moves.
func (skeleton *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(skeleton.element, ui.KeyVariant, string(variant))
	return skeleton
}

// Element returns the skeleton's element.
func (skeleton *RootComponent) Element() *element.HtmlElement { return skeleton.element }

// Component returns the skeleton for utility styles.
func (skeleton *RootComponent) Component() *components.Comp {
	return &components.Comp{El: skeleton.element}
}
