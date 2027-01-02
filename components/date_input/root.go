package dateinput

import (
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"strconv"
	"time"
)

// RootComponent is a date input: an optional label and either the
// browser's date input or the segments with their hidden input.
type RootComponent struct {
	element *element.HtmlElement
	label   *element.HtmlElement
	// labelWording is what the label says.
	labelWording wording
	field        *element.HtmlElement
	name         string
	identifier   string
	value        string
	min          string
	max          string
	// order and separator are those the app chose, or empty to take the
	// page's language's.
	order     Order
	separator string
	// language is the language a page renders the input in, once its
	// localizer runs; until then the input reads in English.
	language       i18n.Language
	segmented      bool
	submitted      bool
	accessibleName wording
	disabled       bool
	readOnly       bool
	required       bool
	invalid        bool
}

// Root renders a date input using the browser's own. name is the field
// name forms submit the date under; it also gives the input's elements
// their ids, so it must be unique on the page.
func Root(name string) *RootComponent {
	input := &RootComponent{
		element:    element.Div().Element(),
		name:       name,
		identifier: identifier(name),
		submitted:  true,
	}
	recipe.Part(input.element, ui.RootPart)
	input.update()
	return input
}

// update renders the field for the current options.
func (input *RootComponent) update() {
	if input.field != nil {
		input.element.GetNode().RemoveChild(input.field.GetNode())
	}
	if input.segmented {
		input.field = input.segments()
	} else {
		input.field = input.native()
	}
	input.element.Children(input.field)
	input.element.RemoveAttribute("data-disabled")
	input.element.RemoveAttribute("data-invalid")
	if input.disabled {
		input.element.AddAttributeBool("data-disabled")
	}
	if input.invalid {
		input.element.AddAttributeBool("data-invalid")
	}
	input.element.AddAttribute("data-mode", map[bool]string{true: "segmented", false: "native"}[input.segmented])
	input.followLanguage()
}

// native renders the browser's date input.
func (input *RootComponent) native() *element.HtmlElement {
	field := element.Input().TypeDate().Name(input.name).Element()
	recipe.Part(field, partInput)
	field.Id(element.ElementIdentifier(input.identifier))
	for attribute, value := range map[string]string{"value": input.value, "min": input.min, "max": input.max} {
		if value != "" {
			field.AddAttribute(attribute, value)
		}
	}
	if !input.accessibleName.empty() {
		input.accessibleName.nameOf(field)
	}
	if !input.submitted {
		field.RemoveAttribute("name")
	}
	input.states(field)
	return field
}

// segments renders the day, month and year spin buttons and the hidden
// input holding the date.
func (input *RootComponent) segments() *element.HtmlElement {
	control := element.Div().Element()
	recipe.Part(control, partControl)
	control.Id(element.ElementIdentifier(input.identifier))
	control.RoleGroup()
	if input.label != nil {
		control.AriaLabelledBy(element.ElementIdentifier(input.identifier + "-label"))
	}
	if !input.accessibleName.empty() {
		input.accessibleName.nameOf(control)
	}
	values := map[string]string{}
	if parsed, err := time.Parse(isoLayout, input.value); err == nil {
		values = map[string]string{"year": strconv.Itoa(parsed.Year()), "month": strconv.Itoa(int(parsed.Month())), "day": strconv.Itoa(parsed.Day())}
	}
	written := input.writtenDate()
	placeholders := map[string]string{}
	for name, phrase := range segmentPlaceholders {
		placeholders[name] = phrase.In(input.shownLanguage())
	}
	for index, name := range written.order.segments() {
		if index > 0 {
			control.Children(separatorOf(written.separator))
		}
		segment := element.Span().Element()
		recipe.Part(segment, partSegment)
		segment.RoleSpinButton()
		segment.AddAttribute("data-segment", name)
		segment.AriaLabelTranslation(segmentLabels[name])
		segment.AriaValueMinimum(1)
		segment.AriaValueMaximum(float64(segmentMaximums[name]))
		segment.AddAttribute("inputmode", "numeric")
		if values[name] != "" {
			if number, err := strconv.ParseFloat(values[name], 64); err == nil {
				segment.AriaValueNow(number)
			}
			segment.AriaValueText(values[name])
			segment.Children(element.Text(padded(values[name], name)))
		} else {
			segment.AriaValueTextTranslation(messages.Messages.Empty())
			segment.AddAttributeBool("data-placeholder-shown")
			segment.Children(element.Text(placeholders[name]))
		}
		if !input.disabled {
			segment.TabIndex(0)
		}
		input.states(segment)
		segmentBinding.Bind(segment)
		control.Children(segment)
	}
	if written.ending != "" {
		control.Children(separatorOf(written.ending))
	}
	hidden := element.Input().TypeHidden().Name(input.name).Value(input.value).Element()
	recipe.Part(hidden, partHiddenInput)
	if !input.submitted {
		hidden.RemoveAttribute("name")
	}
	if input.disabled {
		hidden.AddAttributeBool("disabled")
	}
	hiddenInputBinding.Bind(hidden)
	control.Children(hidden)
	rootBinding.Bind(input.element)
	emptyMessage.Attach(input.element, messages.Messages.Templates().Empty())
	dateInputData.Attach(input.element, engineOptions{Value: input.value, Min: input.min, Max: input.max, Placeholders: placeholders})
	return control
}

// separatorOf renders text written between segments, or after the last,
// hidden from assistive technology, which reads each segment by name.
func separatorOf(text string) *element.HtmlElement {
	separator := element.Span(element.Text(text)).Element()
	recipe.Part(separator, partSeparator)
	separator.AriaHidden(true)
	return separator
}

// states marks an input element, or a segment, disabled, read-only,
// required or invalid.
func (input *RootComponent) states(target *element.HtmlElement) {
	native := !input.segmented
	if input.disabled {
		if native {
			target.AddAttributeBool("disabled")
		} else {
			target.AriaDisabled(true)
		}
	}
	if input.readOnly {
		if native {
			target.AddAttributeBool("readonly")
		} else {
			target.AriaReadOnly(true)
		}
	}
	if input.required {
		if native {
			target.AddAttributeBool("required")
		} else {
			target.AriaRequired(true)
		}
	}
	if input.invalid {
		target.AriaInvalid(true)
	}
}

// padded shows a segment's number with leading zeros.
func padded(value string, segment string) string {
	width := 2
	if segment == "year" {
		width = 4
	}
	for len(value) < width {
		value = "0" + value
	}
	return value
}
