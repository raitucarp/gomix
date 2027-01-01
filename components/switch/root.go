package switchcontrol

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a switch with its label.
type RootComponent struct {
	element *element.HtmlElement
	input   *element.HtmlElement
}

// Root renders a switch labelled by its children. Without children, give
// it a label with a Field.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	theElement.ChangeTagName("label")
	recipe.Part(theElement, ui.RootPart)

	input := element.Input().Element()
	input.AddAttribute("type", "checkbox")
	input.Role("switch")
	recipe.Part(input, partInput)
	thumb := element.Span().Element()
	recipe.Part(thumb, partThumb)
	control := element.Span(input, thumb).Element()
	recipe.Part(control, partControl)
	theElement.Children(control)

	if len(children) > 0 {
		label := element.Span().Element()
		recipe.Part(label, partLabel)
		for _, child := range children {
			label.Children(child.Element())
		}
		theElement.Children(label)
	}
	return &RootComponent{element: theElement, input: input}
}

// Name sets the name the value is submitted under while the switch is on.
func (control *RootComponent) Name(name string) *RootComponent {
	control.input.AddAttribute("name", name)
	return control
}

// Value sets the value submitted while the switch is on; it is "on" when
// not set.
func (control *RootComponent) Value(value string) *RootComponent {
	control.input.AddAttribute("value", value)
	return control
}

// Checked turns the switch on when the page loads.
func (control *RootComponent) Checked() *RootComponent {
	control.input.AddAttributeBool("checked")
	return control
}

// Id sets the id of the switch input.
func (control *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	control.input.AddAttribute("id", string(identifier))
	return control
}

// Required makes the form refuse to submit until the switch is on.
func (control *RootComponent) Required() *RootComponent {
	control.input.AddAttributeBool("required")
	return control
}

// Disabled disables the switch: it is dimmed, cannot be focused and is
// not submitted.
func (control *RootComponent) Disabled() *RootComponent {
	control.input.AddAttributeBool("disabled")
	control.element.AddAttributeBool("data-disabled")
	return control
}

// ReadOnly keeps the switch in its state while still submitting it.
func (control *RootComponent) ReadOnly() *RootComponent {
	behavior.CheckableReadOnly(control.input)
	control.element.AddAttributeBool("data-readonly")
	return control
}

// Invalid marks the switch as wrong: its track turns red and assistive
// technology announces it.
func (control *RootComponent) Invalid() *RootComponent {
	control.input.Aria("invalid", "true")
	control.element.AddAttributeBool("data-invalid")
	return control
}

// Variant sets the switch's look.
func (control *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(control.element, ui.KeyVariant, string(variant))
	return control
}

// Size sets the size of the track, thumb and label.
func (control *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(control.element, ui.KeySize, string(size))
	return control
}

// Palette sets the colour of the track while on, and of the focus ring.
func (control *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(control.element, palette)
	return control
}

// Element returns the switch's element.
func (control *RootComponent) Element() *element.HtmlElement { return control.element }

// Component returns the switch for utility styles.
func (control *RootComponent) Component() *components.Comp {
	return &components.Comp{El: control.element}
}
