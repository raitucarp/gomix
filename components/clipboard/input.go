package clipboard

// InputComponent shows the clipboard's value in a read-only text field.
type InputComponent struct {
	element *HtmlElement
}

// Input renders a read-only text field showing the clipboard's value, so
// it can also be selected and copied by hand.
func Input() *InputComponent {
	element := Span().Element()
	element.ChangeTagName("input")
	element.AddAttribute("type", "text")
	element.AddAttributeBool("readonly")
	recipe.Part(element, partInput)
	return &InputComponent{element: element}
}

// Label names the field for assistive technology when no Label part does.
func (input *InputComponent) Label(text string) *InputComponent {
	input.element.Aria("label", text)
	return input
}

// Id sets the field's id, for a Label part to name it.
func (input *InputComponent) Id(id string) *InputComponent {
	input.element.Id(id)
	return input
}

// Element returns the input's element.
func (input *InputComponent) Element() *HtmlElement { return input.element }
