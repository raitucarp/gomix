package native_radio

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a native radio button.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a native radio button.
func Root() *RootComponent {
	element := element.Input().Type(element.RadioInputType).Element()
	recipe.Part(element, ui.RootPart)
	return &RootComponent{element: element}
}

// Name sets the name the value is submitted under.
func (radio *RootComponent) Name(name string) *RootComponent {
	radio.element.AddAttribute("name", name)
	return radio
}

// Value sets the value submitted when the radio button is checked.
func (radio *RootComponent) Value(value string) *RootComponent {
	radio.element.AddAttribute("value", value)
	return radio
}

// Checked checks the radio button when the page loads.
func (radio *RootComponent) Checked() *RootComponent {
	radio.element.AddAttributeBool("checked")
	return radio
}

// Disabled turns the radio button off: it cannot be changed or submitted.
func (radio *RootComponent) Disabled() *RootComponent {
	radio.element.AddAttributeBool("disabled")
	return radio
}

// Required stops the form from submitting until the radio button is checked.
func (radio *RootComponent) Required() *RootComponent {
	radio.element.AddAttributeBool("required")
	return radio
}

// Palette tints the radio button with a palette's fill.
func (radio *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(radio.element, palette)
	return radio
}

// Element returns the input element.
func (radio *RootComponent) Element() *element.HtmlElement { return radio.element }

// Component returns the radio button for utility styles.
func (radio *RootComponent) Component() *components.Comp { return &components.Comp{El: radio.element} }
