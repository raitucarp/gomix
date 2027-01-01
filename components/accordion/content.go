package accordion

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the section an item shows when open.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders an item's section.
func Content(children ...components.IsComponent) *ContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("role", "region")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
