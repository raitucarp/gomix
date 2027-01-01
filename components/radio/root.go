package radio

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is one radio with its label.
type RootComponent struct {
	element *element.HtmlElement
	input   *element.HtmlElement
}

// Root renders a radio labelled by its children. Put radios in a Group,
// which names them so that one is selected at a time.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	theElement.ChangeTagName("label")
	recipe.Part(theElement, partItem)

	input := element.Input().Element()
	input.AddAttribute("type", "radio")
	recipe.Part(input, partInput)
	indicator := glyph.Render(glyph.Disc)
	recipe.Part(indicator, partIndicator)
	control := element.Span(input, indicator).Element()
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

// Value sets the value submitted while this radio is selected.
func (radio *RootComponent) Value(value string) *RootComponent {
	radio.input.AddAttribute("value", value)
	return radio
}

// Checked selects this radio when the page loads.
func (radio *RootComponent) Checked() *RootComponent {
	radio.input.AddAttributeBool("checked")
	return radio
}

// Id sets the id of the radio input.
func (radio *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	radio.input.AddAttribute("id", string(identifier))
	return radio
}

// Disabled disables this radio: it is dimmed and skipped by the arrow
// keys.
func (radio *RootComponent) Disabled() *RootComponent {
	radio.input.AddAttributeBool("disabled")
	radio.element.AddAttributeBool("data-disabled")
	return radio
}

// Element returns the radio's element.
func (radio *RootComponent) Element() *element.HtmlElement { return radio.element }
