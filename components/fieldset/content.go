package fieldset

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent holds the fieldset's fields.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders the fieldset's controls or fields, spaced as a stack.
func Content(children ...components.IsComponent) *ContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
