package field

// HelperTextComponent is a hint about what to enter.
type HelperTextComponent struct {
	element *HtmlElement
}

// HelperText renders a hint shown under the control and read out with it.
func HelperText(children ...IsComponent) *HelperTextComponent {
	element := Div().Element()
	recipe.Part(element, partHelperText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &HelperTextComponent{element: element}
}

// Element returns the helper text's element.
func (helper *HelperTextComponent) Element() *HtmlElement { return helper.element }
