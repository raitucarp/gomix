package checkbox

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a checkbox with its label.
type RootComponent struct {
	element *element.HtmlElement
	input   *element.HtmlElement
}

// Root renders a checkbox labelled by its children. Without children, give
// it a label with a Field.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	theElement.ChangeTagName("label")
	recipe.Part(theElement, ui.RootPart)

	input := element.Input().Element()
	input.AddAttribute("type", "checkbox")
	recipe.Part(input, partInput)
	control := element.Span(input).Element()
	recipe.Part(control, partControl)
	for _, theGlyph := range []struct {
		name ui.GlyphName
		part string
	}{{ui.GlyphCheck, partIndicator}, {ui.GlyphMinus, partIndeterminate}} {
		indicator := glyph.Render(theGlyph.name)
		recipe.Part(indicator, theGlyph.part)
		control.Children(indicator)
	}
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

// Name sets the name the value is submitted under.
func (checkbox *RootComponent) Name(name string) *RootComponent {
	checkbox.input.AddAttribute("name", name)
	return checkbox
}

// Value sets the value submitted while the checkbox is ticked; it is "on"
// when not set.
func (checkbox *RootComponent) Value(value string) *RootComponent {
	checkbox.input.AddAttribute("value", value)
	return checkbox
}

// Checked ticks the checkbox when the page loads.
func (checkbox *RootComponent) Checked() *RootComponent {
	checkbox.input.AddAttributeBool("checked")
	return checkbox
}

// Indeterminate shows the checkbox as mixed, such as a "select all" box
// when only some items are selected, until the user changes it.
func (checkbox *RootComponent) Indeterminate() *RootComponent {
	behavior.CheckableIndeterminate(checkbox.input)
	return checkbox
}

// Id sets the id of the checkbox input.
func (checkbox *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	checkbox.input.AddAttribute("id", string(identifier))
	return checkbox
}

// Required makes the form refuse to submit until the checkbox is ticked.
func (checkbox *RootComponent) Required() *RootComponent {
	checkbox.input.AddAttributeBool("required")
	return checkbox
}

// Disabled disables the checkbox: it is dimmed, cannot be focused and is
// not submitted.
func (checkbox *RootComponent) Disabled() *RootComponent {
	checkbox.input.AddAttributeBool("disabled")
	checkbox.element.AddAttributeBool("data-disabled")
	return checkbox
}

// ReadOnly keeps the checkbox in its state while still submitting it.
func (checkbox *RootComponent) ReadOnly() *RootComponent {
	behavior.CheckableReadOnly(checkbox.input)
	checkbox.element.AddAttributeBool("data-readonly")
	return checkbox
}

// Invalid marks the checkbox as wrong: its box turns red and assistive
// technology announces it.
func (checkbox *RootComponent) Invalid() *RootComponent {
	checkbox.input.Aria("invalid", "true")
	checkbox.element.AddAttributeBool("data-invalid")
	return checkbox
}

// Variant sets the checkbox's look.
func (checkbox *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(checkbox.element, ui.KeyVariant, string(variant))
	return checkbox
}

// Size sets the size of the box and label.
func (checkbox *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(checkbox.element, ui.KeySize, string(size))
	return checkbox
}

// Palette sets the colour of the ticked box and the focus ring.
func (checkbox *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(checkbox.element, palette)
	return checkbox
}

// Element returns the checkbox's element.
func (checkbox *RootComponent) Element() *element.HtmlElement { return checkbox.element }

// Component returns the checkbox for utility styles.
func (checkbox *RootComponent) Component() *components.Comp {
	return &components.Comp{El: checkbox.element}
}
