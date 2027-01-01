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
	tag := element.Div().Element()
	recipe.Part(tag, partContent)
	tag.RoleRegion()
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &ContentComponent{element: tag}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
