package floating_panel

// ContentComponent is the panel: a manual popover element holding the
// panel's header and body.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders the panel, hidden until its trigger opens it.
func Content(children ...IsComponent) *ContentComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.AddAttribute("popover", "manual")
	element.Role("dialog")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the panel for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }
