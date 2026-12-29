package menu

// ContentComponent is a list of items: a popover element with the menu
// role holding the panel.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders a list of items, for the menu or for a submenu. Its
// items form one focus group.
func Content(children ...IsComponent) *ContentComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.Popover()
	element.Role("menu")
	RovingFocus(element, RovingOptions{Orientation: OrientationVertical})
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }
