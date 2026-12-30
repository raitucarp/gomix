package hover_card

// ContentComponent is the card: a hint popover holding the panel.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders the card. It may hold links and buttons, which stay
// reachable while the pointer is over the card.
func Content(children ...IsComponent) *ContentComponent {
	panel := Div().Element()
	recipe.Part(panel, partContent)
	for _, child := range children {
		panel.Children(child.Element())
	}
	element := Div(panel).Element()
	recipe.Part(element, partPositioner)
	element.AddAttribute("popover", "hint")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the card for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }
