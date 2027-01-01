package native_select

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// OptionComponent is one choice of a select.
type OptionComponent struct {
	element *element.HtmlElement
}

// Option renders a choice that submits value and shows its children.
func Option(value string, children ...components.IsComponent) *OptionComponent {
	element := element.Div().Element()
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
func (option *OptionComponent) Element() *element.HtmlElement { return option.element }
