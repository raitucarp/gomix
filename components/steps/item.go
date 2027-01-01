package steps

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one step: its indicator, title and description, and
// the separator joining it to the next step.
type ItemComponent struct {
	element   *element.HtmlElement
	trigger   *element.HtmlElement
	indicator *element.HtmlElement
	numeral   *element.HtmlElement
}

// Item renders a step. Its children, usually a Title and a Description,
// sit beside the indicator, which shows the step's number, or a check once
// the step is complete.
func Item(children ...components.IsComponent) *ItemComponent {
	numeral := element.Span().Element()
	recipe.Part(numeral, partNumber)
	check := glyph.Render(ui.GlyphCheck)
	recipe.Part(check, partCheck)
	indicator := element.Span(numeral, check).Element()
	recipe.Part(indicator, partIndicator)

	text := element.Span().Element()
	recipe.Part(text, partText)
	for _, child := range children {
		text.Children(child.Element())
	}
	trigger := element.Div(indicator, text).Element()
	recipe.Part(trigger, partTrigger)

	element := element.Li(trigger).Element()
	recipe.Part(element, partItem)
	return &ItemComponent{element: element, trigger: trigger, indicator: indicator, numeral: numeral}
}

// Element returns the step's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
