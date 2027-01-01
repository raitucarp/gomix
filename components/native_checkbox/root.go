package native_checkbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a native checkbox.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a native checkbox.
func Root() *RootComponent {
	element := element.Input().Type(element.CheckboxInputType).Element()
	recipe.Part(element, ui.RootPart)
	return &RootComponent{element: element}
}

// Name sets the name the value is submitted under.
func (checkbox *RootComponent) Name(name string) *RootComponent {
	checkbox.element.AddAttribute("name", name)
	return checkbox
}

// Value sets the value submitted when the checkbox is checked.
func (checkbox *RootComponent) Value(value string) *RootComponent {
	checkbox.element.AddAttribute("value", value)
	return checkbox
}

// Checked checks the checkbox when the page loads.
func (checkbox *RootComponent) Checked() *RootComponent {
	checkbox.element.AddAttributeBool("checked")
	return checkbox
}

// Disabled turns the checkbox off: it cannot be changed or submitted.
func (checkbox *RootComponent) Disabled() *RootComponent {
	checkbox.element.AddAttributeBool("disabled")
	return checkbox
}

// Required stops the form from submitting until the checkbox is checked.
func (checkbox *RootComponent) Required() *RootComponent {
	checkbox.element.AddAttributeBool("required")
	return checkbox
}

// Palette tints the checkbox with a palette's fill.
func (checkbox *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(checkbox.element, palette)
	return checkbox
}

// Element returns the input element.
func (checkbox *RootComponent) Element() *element.HtmlElement { return checkbox.element }

// Component returns the checkbox for utility styles.
func (checkbox *RootComponent) Component() *components.Comp {
	return &components.Comp{El: checkbox.element}
}
