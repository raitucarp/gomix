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
	tag := element.Div().Element()
	recipe.Part(tag, partContent)
	tag.RoleTabPanel()
	tag.AddAttribute("tabindex", "0")
	tag.AddAttribute("data-value", value)
	contentBinding.Bind(tag)
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &ContentComponent{value: value, element: tag}
}

// Element returns the panel's element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }
