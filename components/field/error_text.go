package field

// ErrorTextComponent says what is wrong with the value.
type ErrorTextComponent struct {
	element *HtmlElement
}

// ErrorText renders a message shown, and read out with the control, only
// while the field is invalid.
func ErrorText(children ...IsComponent) *ErrorTextComponent {
	element := Div().Element()
	recipe.Part(element, partErrorText)
	for _, child := range children {
		element.Children(child.Element())
	}
	element.AddAttributeBool("hidden")
	return &ErrorTextComponent{element: element}
}

// Element returns the error text's element.
func (errorText *ErrorTextComponent) Element() *HtmlElement { return errorText.element }
