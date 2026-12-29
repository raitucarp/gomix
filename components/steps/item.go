package steps

// ItemComponent is one step: its indicator, title and description, and
// the separator joining it to the next step.
type ItemComponent struct {
	element   *HtmlElement
	trigger   *HtmlElement
	indicator *HtmlElement
	numeral   *HtmlElement
}

// Item renders a step. Its children, usually a Title and a Description,
// sit beside the indicator, which shows the step's number, or a check once
// the step is complete.
func Item(children ...IsComponent) *ItemComponent {
	numeral := Span().Element()
	recipe.Part(numeral, partNumber)
	check := GlyphRender(GlyphCheck)
	recipe.Part(check, partCheck)
	indicator := Span(numeral, check).Element()
	recipe.Part(indicator, partIndicator)

	text := Span().Element()
	recipe.Part(text, partText)
	for _, child := range children {
		text.Children(child.Element())
	}
	trigger := Div(indicator, text).Element()
	recipe.Part(trigger, partTrigger)

	element := Li(trigger).Element()
	recipe.Part(element, partItem)
	return &ItemComponent{element: element, trigger: trigger, indicator: indicator, numeral: numeral}
}

// Element returns the step's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
