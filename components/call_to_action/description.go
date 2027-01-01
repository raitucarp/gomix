package call_to_action

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is the line under a call to action's title.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders a line under the title, such as what it costs or
// that no card is needed.
func Description(children ...components.IsComponent) *DescriptionComponent {
	return &DescriptionComponent{element: part(element.P().Element(), partDescription, children)}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }
