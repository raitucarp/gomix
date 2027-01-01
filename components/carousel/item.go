package carousel

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one slide.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item renders a slide, announced as "slide, 2 of 5".
func Item(children ...components.IsComponent) *ItemComponent {
	element := element.Div().Element()
	recipe.Part(element, partItem)
	element.Role("group")
	element.Aria("roledescription", "slide")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Element returns the slide's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
