package tooltip

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the label: a hint popover holding the text.
type ContentComponent struct {
	element *element.HtmlElement
	panel   *element.HtmlElement
}

// Content renders the tooltip's text. Keep it short and plain: it is read
// out as the trigger's description, so links or buttons in it cannot be
// reached.
func Content(children ...components.IsComponent) *ContentComponent {
	panel := element.Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := element.Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.AddAttribute("popover", "hint")
	element.Role("tooltip")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the label for utility styles.
func (content *ContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.panel}
}
