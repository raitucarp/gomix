package native_select

// OptionComponent is one choice of a select.
type OptionComponent struct {
	element *HtmlElement
}

// Option renders a choice that submits value and shows its children.
func Option(value string, children ...IsComponent) *OptionComponent {
	element := Div().Element()
	element.ChangeTagName("option")
	recipe.Part(element, partOption)
	element.AddAttribute("value", value)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &OptionComponent{element: element}
}

// Disabled shows the choice but keeps it from being picked.
func (option *OptionComponent) Disabled() *OptionComponent {
	option.element.AddAttributeBool("disabled")
	return option
}

// Element returns the option's element.
func (option *OptionComponent) Element() *HtmlElement { return option.element }
