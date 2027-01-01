package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemGroupComponent is a set of related items under a label.
type ItemGroupComponent struct {
	element *element.HtmlElement
}

// ItemGroup renders a set of related items. Start it with an item group
// label, which names it.
func ItemGroup(children ...components.IsComponent) *ItemGroupComponent {
	element := element.Div().Element()
	recipe.Part(element, partItemGroup)
	element.Role("group")
	appendChildren(element, children)
	return &ItemGroupComponent{element: element}
}

// Element returns the group's element.
func (group *ItemGroupComponent) Element() *element.HtmlElement { return group.element }
