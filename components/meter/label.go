package meter

// LabelComponent names a meter.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders what the meter measures, such as "Storage". It
// names the meter for assistive technology.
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
