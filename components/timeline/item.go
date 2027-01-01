package timeline

import "github.com/raitucarp/gomix/element"

// ItemComponent is one event of a timeline.
type ItemComponent struct {
	element *element.HtmlElement
}

// Item renders an event: its indicator on the line, joined to the next
// item's, and its content after the line.
func Item(indicator *IndicatorComponent, content *ContentComponent) *ItemComponent {
	separator := element.Div().Element()
	recipe.Part(separator, partSeparator)
	connector := element.Div(separator, indicator.element).Element()
	recipe.Part(connector, partConnector)
	connector.AddAttribute("aria-hidden", "true")

	element := element.Li(connector, content.element).Element()
	recipe.Part(element, partItem)
	return &ItemComponent{element: element}
}

// Before adds content before the line, such as the time of the event,
// opposite the item's content.
func (item *ItemComponent) Before(content *ContentComponent) *ItemComponent {
	content.element.AddAttributeBool("data-before")
	item.element.AddAttributeBool("data-before")
	item.element.Children(content.element)
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
