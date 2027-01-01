package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// BodyComponent holds the main content of the popover.
type BodyComponent struct {
	element *element.HtmlElement
}

// Body renders the main content of the popover.
func Body(children ...components.IsComponent) *BodyComponent {
	element := element.Div().Element()
	recipe.Part(element, partBody)
	appendChildren(element, children)
	return &BodyComponent{element: element}
}

// Element returns the body's element.
func (body *BodyComponent) Element() *element.HtmlElement { return body.element }

// Component returns the body for utility styles.
func (body *BodyComponent) Component() *components.Comp { return &components.Comp{El: body.element} }
