package input

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a text input.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a text input.
func Root() *RootComponent {
	input := &RootComponent{element: element.Input().Element()}
	input.element.AddAttribute("type", string(TypeText))
	recipe.Part(input.element, ui.RootPart)
	return input
}

// Type sets the kind of text the input takes.
func (input *RootComponent) Type(kind Type) *RootComponent {
	input.element.AddAttribute("type", string(kind))
	return input
}

// Name sets the name the value is submitted under.
func (input *RootComponent) Name(name string) *RootComponent {
	input.element.AddAttribute("name", name)
	return input
}

// Value sets the initial value.
func (input *RootComponent) Value(value string) *RootComponent {
	input.element.AddAttribute("value", value)
	return input
}

// Placeholder sets the hint shown while the input is empty. It is not a
// label: give the input one with a Field.
func (input *RootComponent) Placeholder(text string) *RootComponent {
	input.element.AddAttribute("placeholder", text)
	return input
}

// AutoComplete tells autofill what the value is: AutoCompleteEmail(),
// AutoCompleteGivenName(), AutoCompleteOneTimeCode().
func (input *RootComponent) AutoComplete(value element.InputAutoCompleteValue) *RootComponent {
	input.element.AddAttribute("autocomplete", string(value))
	return input
}

// Pattern sets a regular expression the value must match.
func (input *RootComponent) Pattern(expression string) *RootComponent {
	input.element.AddAttribute("pattern", expression)
	return input
}

// MaxLength sets the longest value, in characters.
func (input *RootComponent) MaxLength(characters int) *RootComponent {
	input.element.AddAttribute("maxlength", strconv.Itoa(characters))
	return input
}

// Id sets the input's id.
func (input *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	input.element.AddAttribute("id", string(identifier))
	return input
}

// Required makes the form refuse to submit while the input is empty.
func (input *RootComponent) Required() *RootComponent {
	input.element.AddAttributeBool("required")
	return input
}

// Disabled disables the input: it is dimmed, cannot be focused and is not
// submitted.
func (input *RootComponent) Disabled() *RootComponent {
	input.element.AddAttributeBool("disabled")
	return input
}

// ReadOnly lets the value be selected and submitted but not changed.
func (input *RootComponent) ReadOnly() *RootComponent {
	input.element.AddAttributeBool("readonly")
	return input
}

// Invalid marks the value as wrong: the border turns red and assistive
// technology announces it.
func (input *RootComponent) Invalid() *RootComponent {
	input.element.AriaInvalid(true)
	input.element.AddAttributeBool("data-invalid")
	return input
}

// Variant sets the input's look.
func (input *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(input.element, ui.KeyVariant, string(variant))
	return input
}

// Size sets the input's height, padding and text size.
func (input *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(input.element, ui.KeySize, string(size))
	return input
}

// Palette sets the colour of the focus ring.
func (input *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(input.element, palette)
	return input
}

// Element returns the input's element.
func (input *RootComponent) Element() *element.HtmlElement { return input.element }

// Component returns the input for utility styles.
func (input *RootComponent) Component() *components.Comp { return &components.Comp{El: input.element} }
