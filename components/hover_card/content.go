package hover_card

// ContentComponent is the card: a hint popover holding the panel.
type ContentComponent struct {
	element *HtmlElement
	panel   *HtmlElement
}

// Content renders the card. It may hold links and buttons, which stay
// reachable while the pointer is over the card. The card and its panel
// are spans, so a hover card can sit in a paragraph: a div there would
// end the paragraph early. Inside a paragraph, give it text-level
// children too.
func Content(children ...IsComponent) *ContentComponent {
	panel := Span().Element()
	recipe.Part(panel, partContent)
	for _, child := range children {
		panel.Children(child.Element())
	}
	element := Span(panel).Element()
	recipe.Part(element, partPositioner)
	element.AddAttribute("popover", "hint")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }

// Component returns the card for utility styles.
func (content *ContentComponent) Component() *Comp { return &Comp{El: content.panel} }
