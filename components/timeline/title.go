package timeline

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent names an item's event.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders the name of an item's event.
func Title(children ...components.IsComponent) *TitleComponent {
	element := element.Div().Element()
	recipe.Part(element, partTitle)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }
