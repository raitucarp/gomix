package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// CompletedContentComponent is the panel shown once every step is done.
type CompletedContentComponent struct {
	element *element.HtmlElement
}

// CompletedContent renders the panel shown after the last step, such as a
// confirmation.
func CompletedContent(children ...components.IsComponent) *CompletedContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partCompletedContent)
	completedContentBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CompletedContentComponent{element: element}
}

// Element returns the panel's element.
func (content *CompletedContentComponent) Element() *element.HtmlElement { return content.element }
