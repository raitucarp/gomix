package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the floating box: a popover element holding the
// panel.
type ContentComponent struct {
	element *element.HtmlElement
	panel   *element.HtmlElement
}

// Content renders the floating box. It opens when the trigger is pressed
// and closes on Escape, on a click outside it, or from a close trigger.
func Content(children ...components.IsComponent) *ContentComponent {
	panel := element.Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := element.Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.Popover()
	element.Role("dialog")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.panel}
}
