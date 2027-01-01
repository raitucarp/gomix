package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is a list of items: a popover element with the menu
// role holding the panel.
type ContentComponent struct {
	element *element.HtmlElement
	panel   *element.HtmlElement
}

// Content renders a list of items, for the menu or for a submenu. Its
// items form one focus group.
func Content(children ...components.IsComponent) *ContentComponent {
	panel := element.Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := element.Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.Popover()
	element.Role("menu")
	behavior.RovingFocus(element, behavior.RovingOptions{Orientation: ui.OrientationVertical})
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.panel}
}
