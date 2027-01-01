package tag

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// EndElementComponent is what a tag shows after its label, such as a close
// trigger or a count.
type EndElementComponent struct {
	element *element.HtmlElement
}

// EndElement renders what a tag shows after its label.
func EndElement(children ...components.IsComponent) *EndElementComponent {
	element := element.Span().Element()
	recipe.Part(element, partEndElement)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &EndElementComponent{element: element}
}

// Element returns the end element's element.
func (end *EndElementComponent) Element() *element.HtmlElement { return end.element }
