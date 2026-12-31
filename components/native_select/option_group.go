package native_select

// OptionGroupComponent is a labelled set of choices within a select.
type OptionGroupComponent struct {
	element *HtmlElement
}

// OptionGroup renders choices under a heading the picker shows.
func OptionGroup(label string, options ...*OptionComponent) *OptionGroupComponent {
	element := Div().Element()
	element.ChangeTagName("optgroup")
	recipe.Part(element, partOptionGroup)
	element.AddAttribute("label", label)
	for _, option := range options {
		element.Children(option.element)
	}
	return &OptionGroupComponent{element: element}
}

// Element returns the group's element.
func (group *OptionGroupComponent) Element() *HtmlElement { return group.element }
