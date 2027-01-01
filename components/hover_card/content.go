package hover_card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the card: a hint popover holding the panel.
type ContentComponent struct {
	element *element.HtmlElement
	panel   *element.HtmlElement
}

// Content renders the card. It may hold links and buttons, which stay
// reachable while the pointer is over the card. The card and its panel
// are spans, so a hover card can sit in a paragraph: a div there would
// end the paragraph early. Inside a paragraph, give it text-level
// children too.
func Content(children ...components.IsComponent) *ContentComponent {
	panel := element.Span().Element()
	recipe.Part(panel, partContent)
	for _, child := range children {
		panel.Children(child.Element())
	}
	element := element.Span(panel).Element()
	recipe.Part(element, partPositioner)
	element.AddAttribute("popover", "hint")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the card for utility styles.
func (content *ContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.panel}
}
