package chat

// DayDividerComponent marks where a new day starts in a log.
type DayDividerComponent struct {
	element *HtmlElement
}

// DayDivider renders a line across the log with children, such as
// "Today" or a date, at its centre.
func DayDivider(children ...IsComponent) *DayDividerComponent {
	element := Div().Element()
	recipe.Part(element, partDivider)

	label := Span().Element()
	recipe.Part(label, partDividerLabel)
	for _, child := range children {
		label.Children(child.Element())
	}
	element.Children(dividerLine(), label, dividerLine())
	return &DayDividerComponent{element: element}
}

// dividerLine is one of the lines beside a day divider's label.
func dividerLine() *HtmlElement {
	line := Span().Element()
	recipe.Part(line, partDividerLine)
	line.Aria("hidden", "true")
	return line
}

// Element returns the divider's element.
func (divider *DayDividerComponent) Element() *HtmlElement { return divider.element }
