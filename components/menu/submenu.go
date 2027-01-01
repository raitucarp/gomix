package menu

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// SubmenuComponent is an item that opens a further list beside it.
type SubmenuComponent struct {
	element *element.HtmlElement
}

// Submenu renders a trigger item and the list it opens to its side.
// identifier is the id of the list and must be unique on the page. The
// right arrow key, a click or hovering opens it; the left arrow key or
// Escape closes it.
func Submenu(identifier element.ElementIdentifier, trigger *TriggerItemComponent, content *ContentComponent) *SubmenuComponent {
	element := element.Div(trigger.element, content.element).Element()
	recipe.Part(element, partSubmenu)
	content.element.Id(identifier)
	trigger.element.AddAttribute("popovertarget", string(identifier))
	trigger.element.Aria("controls", string(identifier))
	anchor(trigger.element, content.element, string(identifier), ui.PlacementRightStart)
	content.element.Aria("labelledby", string(identifier+"-trigger"))
	return &SubmenuComponent{element: element}
}

// Element returns the submenu's element.
func (submenu *SubmenuComponent) Element() *element.HtmlElement { return submenu.element }
