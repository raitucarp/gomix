package tabs

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is a tab panel: the content its tab shows.
type ContentComponent struct {
	value   string
	element *element.HtmlElement
}

// Content renders a tab panel, shown while the Trigger of the same value
// is selected. The panel is focusable, so a keyboard user reaches it with
// Tab straight from the tab list.
func Content(value string, children ...components.IsComponent) *ContentComponent {
	element := element.Div().Element()
	recipe.Part(element, partContent)
	element.Role("tabpanel")
	element.AddAttribute("tabindex", "0")
	element.AddAttribute("data-value", value)
	contentBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{value: value, element: element}
}

// Element returns the panel's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
