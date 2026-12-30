package fieldset

// ErrorTextComponent says what is wrong with the group.
type ErrorTextComponent struct {
	element *HtmlElement
}

// ErrorText renders a message shown, and read out with the group, only
// while the fieldset is invalid.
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
