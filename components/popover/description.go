package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DescriptionComponent is a sentence under the title saying what the
// popover is about.
type DescriptionComponent struct {
	element *element.HtmlElement
}

// Description renders a sentence that describes the popover. The popover is
// described by it.
func Description(children ...components.IsComponent) *DescriptionComponent {
	element := element.P().Element()
	recipe.Part(element, partDescription)
	appendChildren(element, children)
	return &DescriptionComponent{element: element}
}

// Element returns the description's element.
func (description *DescriptionComponent) Element() *element.HtmlElement { return description.element }

// Component returns the description for utility styles.
func (description *DescriptionComponent) Component() *components.Comp {
	return &components.Comp{El: description.element}
}
