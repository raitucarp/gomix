package marquee

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one item of a marquee.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item renders one item of a marquee from children, such as a logo and
// its name. Root wraps other components in an Item itself.
func Item(children ...components.IsComponent) *ItemComponent {
	element := element.Div().Element()
	recipe.Part(element, partItem)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
