package toggle_tip

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ContentComponent is the tip: a popover holding the text.
type ContentComponent struct {
	element *element.HtmlElement
	panel   *element.HtmlElement
}

// Content renders the tip. It is a status region, so assistive
// technology announces the text when it appears. The tip and its panel
// are spans, so a toggle tip can sit in a paragraph: a div there would end
// the paragraph early.
func Content(children ...components.IsComponent) *ContentComponent {
	panel := element.Span().Element()
	recipe.Part(panel, partContent)
	for _, child := range children {
		panel.Children(child.Element())
	}
	element := element.Span(panel).Element()
	recipe.Part(element, partPositioner)
	element.Popover()
	element.Role("status")
	return &ContentComponent{element: element, panel: panel}
}

// Element returns the popover element.
func (content *ContentComponent) Element() *element.HtmlElement { return content.element }

// Component returns the tip for utility styles.
func (content *ContentComponent) Component() *components.Comp {
	return &components.Comp{El: content.panel}
}
