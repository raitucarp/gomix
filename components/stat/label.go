package stat

// LabelComponent names what a stat measures.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders what a stat measures, the term of its description list.
func Label(children ...IsComponent) *LabelComponent {
	element := Div().Element()
	element.ChangeTagName("dt")
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *HtmlElement { return label.element }
