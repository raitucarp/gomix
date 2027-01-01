package native_select

import "github.com/raitucarp/gomix/element"

// OptionGroupComponent is a labelled set of choices within a select.
type OptionGroupComponent struct {
	element *element.HtmlElement
}

// OptionGroup renders choices under a heading the picker shows.
func OptionGroup(label string, options ...*OptionComponent) *OptionGroupComponent {
	element := element.Div().Element()
	element.ChangeTagName("optgroup")
	recipe.Part(element, partOptionGroup)
	element.AddAttribute("label", label)
	for _, option := range options {
		element.Children(option.element)
	}
	return &OptionGroupComponent{element: element}
}

// Element returns the group's element.
func (group *OptionGroupComponent) Element() *element.HtmlElement { return group.element }
