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
	tag := element.Div().Element()
	recipe.Part(tag, partItem)
	tag.RoleGroup()
	tag.AriaRoleDescription("slide")
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &ItemComponent{element: tag}
}

// Element returns the slide's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
