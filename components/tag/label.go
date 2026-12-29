package tag

// LabelComponent is a tag's text, cut to one line when the tag is narrower
// than it.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders a tag's text.
func Label(children ...IsComponent) *LabelComponent {
	element := Span().Element()
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *HtmlElement { return label.element }
