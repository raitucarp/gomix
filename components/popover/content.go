package popover

// ContentComponent is the floating box: a popover element holding the
// panel.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders the floating box. It opens when the trigger is pressed
// and closes on Escape, on a click outside it, or from a close trigger.
func Content(children ...IsComponent) *ContentComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.Popover()
	element.Role("dialog")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }
