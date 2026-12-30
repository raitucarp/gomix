package menu

// SubmenuComponent is an item that opens a further list beside it.
type SubmenuComponent struct {
	element *HtmlElement
}

// Submenu renders a trigger item and the list it opens to its side.
// identifier is the id of the list and must be unique on the page. The
// right arrow key, a click or hovering opens it; the left arrow key or
// Escape closes it.
func Submenu(identifier string, trigger *TriggerItemComponent, content *ContentComponent) *SubmenuComponent {
	element := Div(trigger.element, content.element).Element()
	recipe.Part(element, partSubmenu)
	content.element.Id(identifier)
	trigger.element.AddAttribute("popovertarget", identifier)
	trigger.element.Aria("controls", identifier)
	anchor(trigger.element, content.element, identifier, PlacementRightStart)
	content.element.Aria("labelledby", identifier+"-trigger")
	return &SubmenuComponent{element: element}
}

// Element returns the submenu's element.
func (submenu *SubmenuComponent) Element() *HtmlElement { return submenu.element }
