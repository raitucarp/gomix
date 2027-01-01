package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// ContentComponent is the panel of one step.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders the panel shown while the step at index is current,
// counting from zero.
func Content(index int, children ...components.IsComponent) *ContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("data-index", strconv.Itoa(index))
	contentBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the panel's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
