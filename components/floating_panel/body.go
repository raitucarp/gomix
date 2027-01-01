package floating_panel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// BodyComponent is the panel's main content, which scrolls.
type BodyComponent struct {
	element *element.HtmlElement
}

// Body renders the panel's main content. It scrolls when it is taller
// than the panel and hides while the panel is minimized.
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
