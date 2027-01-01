package skipnav

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the place the skip link moves focus to.
type ContentComponent struct {
	element *element.HtmlElement
}

// Content renders the target of the skip link around children, usually
// the page's main element. It takes focus from the link without joining
// the tab order.
func Content(children ...components.IsComponent) *ContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("id", DefaultTarget)
	element.AddAttribute("tabindex", "-1")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Id names the content, for a link whose Target is not the default.
func (content *ContentComponent) Id(id element.ElementIdentifier) *ContentComponent {
	content.element.AddAttribute("id", string(id))
	return content
}

// Element returns the content's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
