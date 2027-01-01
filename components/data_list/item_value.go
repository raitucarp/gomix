package data_list

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemValueComponent is an item's value.
type ItemValueComponent struct {
	element *element.HtmlElement
}

// ItemValue renders an item's value, a dd, which can hold any content,
// such as a badge or a link.
func ItemValue(children ...components.IsComponent) *ItemValueComponent {
	element := element.Div().Element()
	element.ChangeTagName("dd")
	recipe.Part(element, partItemValue)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemValueComponent{element: element}
}

// Element returns the value's element.
func (value *ItemValueComponent) Element() *element.HtmlElement { return value.element }
