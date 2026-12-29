package clipboard

// LabelComponent names a clipboard's input.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders the name of the clipboard's input. Give it the input's id
// with For.
func Label(children ...IsComponent) *LabelComponent {
	element := Span().Element()
	element.ChangeTagName("label")
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// For ties the label to the input with the given id.
func (label *LabelComponent) For(id string) *LabelComponent {
	label.element.AddAttribute("for", id)
	return label
}

// Element returns the label's element.
func (label *LabelComponent) Element() *HtmlElement { return label.element }
