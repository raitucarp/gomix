package tooltip

// ContentComponent is the label: a hint popover holding the text.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders the tooltip's text. Keep it short and plain: it is read
// out as the trigger's description, so links or buttons in it cannot be
// reached.
func Content(children ...IsComponent) *ContentComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	appendChildren(panel, children)
	element := Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.AddAttribute("popover", "hint")
	element.Role("tooltip")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the label for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }
