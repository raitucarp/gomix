package menu

// TriggerItemComponent is the item that opens a submenu.
type TriggerItemComponent struct {
	element *HtmlElement
}

// TriggerItem renders the item that opens a submenu, followed by a
// chevron. Use it in Submenu.
func TriggerItem(children ...IsComponent) *TriggerItemComponent {
	element := newItem(partTriggerItem, "menuitem", "", children)
	element.RemoveAttribute("data-value")
	element.Aria("haspopup", "menu")
	element.Aria("expanded", "false")
	chevron := GlyphRender(GlyphChevronRight)
	chevron.Style(MsAuto())
	element.Children(chevron)
	return &TriggerItemComponent{element: element}
}

// Disabled keeps the submenu from opening.
func (item *TriggerItemComponent) Disabled() *TriggerItemComponent {
	disable(item.element)
	return item
}

// Element returns the item's element.
func (item *TriggerItemComponent) Element() *HtmlElement { return item.element }
