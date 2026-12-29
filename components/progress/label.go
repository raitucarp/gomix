package progress

// LabelComponent names a progress bar.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders what the bar measures, such as "Uploading photos". It
// names the bar for assistive technology.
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
