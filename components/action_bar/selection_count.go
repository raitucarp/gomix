package action_bar

// SelectionCountComponent is the number of selected items.
type SelectionCountComponent struct {
	element *HtmlElement
}

// SelectionCount renders the number of checked checkboxes the bar
// follows, kept current as they change.
func SelectionCount() *SelectionCountComponent {
	element := Span(Text("0")).Element()
	recipe.Part(element, partSelectionCount)
	return &SelectionCountComponent{element: element}
}

// Element returns the count's element.
func (count *SelectionCountComponent) Element() *HtmlElement { return count.element }
