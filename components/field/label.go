package field

// LabelComponent names the field's control.
type LabelComponent struct {
	element   *HtmlElement
	indicator *HtmlElement
}

// Label renders the field's label. It ends with an asterisk that shows
// while the field is required; the asterisk is hidden from assistive
// technology, which announces the control as required instead.
func Label(children ...IsComponent) *LabelComponent {
	element := Div().Element()
	element.ChangeTagName("label")
	recipe.Part(element, partLabel)
	for _, child := range children {
		element.Children(child.Element())
	}
	indicator := Span(Text("*")).Element()
	recipe.Part(indicator, partRequiredIndicator)
	indicator.Aria("hidden", "true")
	indicator.AddAttributeBool("hidden")
	element.Children(indicator)
	return &LabelComponent{element: element, indicator: indicator}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *HtmlElement { return label.element }
