package clipboard

// ValueTextComponent shows the clipboard's value as text.
type ValueTextComponent struct {
	element *HtmlElement
}

// ValueText renders the clipboard's value as text, such as a link or a
// command to copy.
func ValueText() *ValueTextComponent {
	element := Span().Element()
	recipe.Part(element, partValueText)
	return &ValueTextComponent{element: element}
}

// Element returns the value text's element.
func (text *ValueTextComponent) Element() *HtmlElement { return text.element }
