package chat

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// DayDividerComponent marks where a new day starts in a log.
type DayDividerComponent struct {
	element *element.HtmlElement
}

// DayDivider renders a line across the log with children, such as
// "Today" or a date, at its centre.
func DayDivider(children ...components.IsComponent) *DayDividerComponent {
	part := element.Div().Element()
	recipe.Part(part, partDivider)

	label := element.Span().Element()
	recipe.Part(label, partDividerLabel)
	for _, child := range children {
		label.Children(child.Element())
	}
	part.Children(dividerLine(), label, dividerLine())
	return &DayDividerComponent{element: part}
}

// dividerLine is one of the lines beside a day divider's label.
func dividerLine() *element.HtmlElement {
	line := element.Span().Element()
	recipe.Part(line, partDividerLine)
	line.Aria("hidden", "true")
	return line
}

// Element returns the divider's element.
func (divider *DayDividerComponent) Element() *element.HtmlElement { return divider.element }
