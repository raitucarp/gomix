package dateinput

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"time"
)

// isoLayout formats dates as ISO 8601 calendar dates, as forms submit them.
const isoLayout = "2006-01-02"

// Label shows a label above the field and names the field with it.
func (input *RootComponent) Label(text string) *RootComponent {
	return input.labelWith(textWording(text))
}

// LabelTranslation shows a label above the field and names the field
// with it, said in the page's language.
func (input *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	return input.labelWith(phraseWording(phrase))
}

// labelWith shows words as the field's label.
func (input *RootComponent) labelWith(words wording) *RootComponent {
	if input.label != nil {
		input.element.GetNode().RemoveChild(input.label.GetNode())
	}
	input.labelWording = words
	input.label = element.Label(words.content()).Element()
	recipe.Part(input.label, partLabel)
	input.label.Id(element.ElementIdentifier(input.identifier + "-label"))
	if !input.segmented {
		input.label.AddAttribute("for", input.identifier)
	}
	input.element.GetNode().InsertBefore(input.label.GetNode(), input.element.GetNode().FirstChild)
	input.update()
	return input
}

// Segmented shows day, month and year segments instead of the browser's
// date input, in the order the page's language writes a date unless Order
// sets one: month first in American English, day first in British
// English, Indonesian or Spanish, year first in Japanese or Chinese.
func (input *RootComponent) Segmented() *RootComponent {
	input.segmented = true
	if input.label != nil {
		input.label.RemoveAttribute("for")
	}
	input.update()
	return input
}

// Order sets the order of the segments, and makes the input segmented.
func (input *RootComponent) Order(order Order) *RootComponent {
	input.order = order
	return input.Segmented()
}

// Separator sets the text between segments; the one the page's language
// writes between a date's numbers when not set, such as "/" or ".".
func (input *RootComponent) Separator(text string) *RootComponent {
	input.separator = text
	input.update()
	return input
}

// DefaultValue fills the field with a date when the page loads.
func (input *RootComponent) DefaultValue(date time.Time) *RootComponent {
	input.value = date.Format(isoLayout)
	input.update()
	return input
}

// Min marks dates before date as out of range.
func (input *RootComponent) Min(date time.Time) *RootComponent {
	input.min = date.Format(isoLayout)
	input.update()
	return input
}

// Max marks dates after date as out of range.
func (input *RootComponent) Max(date time.Time) *RootComponent {
	input.max = date.Format(isoLayout)
	input.update()
	return input
}

// Disabled keeps the field from being changed or focused, and leaves its
// date out of forms.
func (input *RootComponent) Disabled() *RootComponent {
	input.disabled = true
	input.update()
	return input
}

// ReadOnly shows the date but keeps it from being changed.
func (input *RootComponent) ReadOnly() *RootComponent {
	input.readOnly = true
	input.update()
	return input
}

// Required marks the date as needed before the form is sent.
func (input *RootComponent) Required() *RootComponent {
	input.required = true
	input.update()
	return input
}

// Invalid marks the date as rejected, for styling and assistive
// technology.
func (input *RootComponent) Invalid() *RootComponent {
	input.invalid = true
	input.update()
	return input
}

// Variant sets the look of the field.
func (input *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(input.element, ui.KeyVariant, string(variant))
	return input
}

// Size sets the field's size.
func (input *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(input.element, ui.KeySize, string(size))
	return input
}

// Palette sets the colours of the focus ring.
func (input *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(input.element, palette)
	return input
}

// Element returns the date input's element.
func (input *RootComponent) Element() *element.HtmlElement { return input.element }

// Component returns the date input for utility styles.
func (input *RootComponent) Component() *components.Comp { return &components.Comp{El: input.element} }
