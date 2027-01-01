package breadcrumb

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one entry of the breadcrumb's list.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item renders an entry holding any children, such as a menu trigger that
// lists sibling pages.
func Item(children ...components.IsComponent) *ItemComponent {
	element := element.Li().Element()
	recipe.Part(element, partItem)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
