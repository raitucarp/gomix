package separator

// Label puts children in the middle of the line, as in "or" between two
// ways to sign in. The label is read as text; the lines on either side
// are decoration.
func (separator *RootComponent) Label(children ...IsComponent) *RootComponent {
	if separator.labelled {
		return separator
	}
	separator.labelled = true
	separator.element.ChangeTagName("div")
	recipe.Set(separator.element, keyLabelled, "true")

	label := Span().Element()
	recipe.Part(label, partLabel)
	for _, child := range children {
		label.Children(child.Element())
	}
	separator.element.Children(line(), label, line())
	separator.describeOrientation()
	return separator
}

// line is one of the two lines either side of a label.
func line() *HtmlElement {
	element := Span().Element()
	recipe.Part(element, partLine)
	element.Aria("hidden", "true")
	return element
}
