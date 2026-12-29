package progress_circle

// ValueTextComponent shows a progress circle's value inside the ring.
type ValueTextComponent struct {
	element *HtmlElement
	custom  bool
}

// ValueText renders the value inside the ring. Without children it shows
// the percentage done, such as "70%"; with them, what they say.
func ValueText(children ...IsComponent) *ValueTextComponent {
	element := Span().Element()
	recipe.Part(element, partValueText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ValueTextComponent{element: element, custom: len(children) > 0}
}

// Element returns the value text's element.
func (valueText *ValueTextComponent) Element() *HtmlElement { return valueText.element }
