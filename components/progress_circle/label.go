package progress_circle

// LabelComponent names a progress circle.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders what the circle measures, beside it. It names the circle
// for assistive technology.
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
