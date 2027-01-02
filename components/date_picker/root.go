package datepicker

import (
	"github.com/raitucarp/gomix/components/calendar"
	dateinput "github.com/raitucarp/gomix/components/date_input"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"

	"strings"
	"time"
)

// isoLayout formats dates as ISO 8601 calendar dates, as forms submit them.
const isoLayout = "2006-01-02"

// RootComponent is a date picker: a label, the date inputs with the button
// opening the calendar, the popover holding the calendar and presets, and
// the hidden input that submits the value.
type RootComponent struct {
	element          *element.HtmlElement
	name             string
	identifier       string
	label            string
	isRange          bool
	value            []time.Time
	today            time.Time
	min              time.Time
	max              time.Time
	disabledWeekdays []time.Weekday
	disabledDates    []time.Time
	// locale and order are those the app chose; without them the
	// calendar and the inputs follow the page's language.
	locale       calendar.Locale
	localeChosen bool
	order        Order
	presets      []Preset
	placement    behavior.Placement
	variant      Variant
	size         Size
	disabled     bool
	required     bool
	invalid      bool
}

// Root renders a date picker for one date. name is the field name forms
// submit the value under; it also gives the picker's elements their ids,
// so it must be unique on the page.
func Root(name string) *RootComponent {
	picker := &RootComponent{
		element:    element.Div().Element(),
		name:       name,
		identifier: identifier(name),
		placement:  behavior.BottomStart,
		variant:    Outline,
		size:       SizeMd,
		today:      time.Now(),
	}
	recipe.Part(picker.element, ui.RootPart)
	rootBinding.Bind(picker.element)
	picker.update()
	return picker
}

// update renders the picker afresh for the current options.
func (picker *RootComponent) update() {
	removeChildren(picker.element)
	id := picker.identifier
	if picker.label != "" {
		label := element.Label(element.Text(picker.label)).Element()
		recipe.Part(label, partLabel)
		label.Id(element.ElementIdentifier(id + "-label"))
		picker.element.Children(label)
	}

	control := element.Div().Element()
	recipe.Part(control, partControl)
	control.RoleGroup()
	if picker.label != "" {
		control.AriaLabelledBy(element.ElementIdentifier(id + "-label"))
	}
	if picker.isRange {
		control.Children(picker.input("start", messages.Messages.StartDate(), messages.Messages.NamedStartDate(picker.label), 0))
		separator := element.Span(element.Text("–")).Element()
		recipe.Part(separator, partRangeSeparator)
		separator.AriaHidden()
		control.Children(separator, picker.input("end", messages.Messages.EndDate(), messages.Messages.NamedEndDate(picker.label), 1))
	} else {
		control.Children(picker.input("date", messages.Messages.Date(), messages.Messages.NamedDate(picker.label), 0))
	}

	trigger := element.Button(glyph.Render(ui.GlyphCalendar)).TypeButton().Element()
	recipe.Part(trigger, partTrigger)
	trigger.AddAttribute("popovertarget", id+"-content")
	trigger.AriaHasPopupDialog()
	trigger.AriaLabelTranslation(picker.chooseLabel())
	if picker.disabled {
		trigger.AddAttributeBool("disabled")
	}
	control.Children(trigger)

	content := element.Div().Element()
	recipe.Part(content, partContent)
	content.Id(element.ElementIdentifier(id + "-content"))
	content.Popover()
	content.RoleDialog()
	content.AriaLabelTranslation(picker.chooseLabel())
	contentBinding.Bind(content)
	if len(picker.presets) > 0 {
		content.Children(picker.presetList())
	}
	content.Children(picker.calendar())

	hidden := element.Input().TypeHidden().Name(picker.name).Value(picker.serialized()).Element()
	recipe.Part(hidden, partHiddenInput)
	hiddenInputBinding.Bind(hidden)
	if picker.disabled {
		hidden.AddAttributeBool("disabled")
	}

	picker.element.Children(control, content, hidden)
	behavior.Anchor(control, content, element.ElementIdentifier(id+"-control"), picker.placement)
	picker.element.RemoveAttribute("data-disabled")
	if picker.disabled {
		picker.element.AddAttributeBool("data-disabled")
	}
	datePickerData.Attach(picker.element, engineOptions{Range: picker.isRange, Value: picker.engineValue()})
}

// input renders one segmented date input: the date, or a range's start
// or end. It is named by name, or by labelledName, which takes the
// picker's label, when the picker has one; either is said in the page's
// language.
func (picker *RootComponent) input(part string, name i18n.Phrase, labelledName i18n.Phrase, index int) *dateinput.RootComponent {
	input := dateinput.Root(picker.name + "-" + part).Segmented().Unsubmitted().
		Variant(dateinput.Variant(picker.variant)).Size(dateinput.Size(picker.size))
	if picker.order != "" {
		input.Order(dateinput.Order(picker.order))
	}
	if picker.label != "" {
		name = labelledName
	}
	input.AccessibleNameTranslation(name)
	if index < len(picker.value) {
		input.DefaultValue(picker.value[index])
	}
	if !picker.min.IsZero() {
		input.Min(picker.min)
	}
	if !picker.max.IsZero() {
		input.Max(picker.max)
	}
	if picker.disabled {
		input.Disabled()
	}
	if picker.required {
		input.Required()
	}
	if picker.invalid {
		input.Invalid()
	}
	input.Element().AddAttribute("data-range-part", part)
	return input
}

// calendar renders the popover's calendar with the picker's options.
func (picker *RootComponent) calendar() *calendar.RootComponent {
	calendar := calendar.Root(picker.name + "-calendar").Unsubmitted().Today(picker.today).Size(picker.calendarSize())
	if picker.localeChosen {
		calendar.Locale(picker.locale)
	}
	switch {
	case picker.isRange && len(picker.value) == 2:
		calendar.DefaultRange(picker.value[0], picker.value[1])
	case picker.isRange:
		calendar.Range()
	case len(picker.value) == 1:
		calendar.DefaultValue(picker.value[0])
	}
	if !picker.min.IsZero() {
		calendar.Min(picker.min)
	}
	if !picker.max.IsZero() {
		calendar.Max(picker.max)
	}
	if len(picker.disabledWeekdays) > 0 {
		calendar.DisabledWeekdays(picker.disabledWeekdays...)
	}
	if len(picker.disabledDates) > 0 {
		calendar.DisabledDates(picker.disabledDates...)
	}
	return calendar
}

// presetList renders the preset buttons.
func (picker *RootComponent) presetList() *element.HtmlElement {
	list := element.Div().Element()
	recipe.Part(list, partPresets)
	list.RoleGroup()
	list.AriaLabelTranslation(messages.Messages.Presets())
	current := picker.serialized()
	for _, preset := range picker.presets {
		button := element.Button(element.Text(preset.Label)).TypeButton().Element()
		recipe.Part(button, partPreset)
		value := preset.value(picker.isRange)
		button.AddAttribute("data-value", value)
		if value == current {
			button.AriaPressed()
		} else {
			button.AriaNotPressed()
		}
		presetBinding.Bind(button)
		list.Children(button)
	}
	return list
}

// serialized is the value forms submit: a date, or a range as an ISO 8601
// interval.
func (picker *RootComponent) serialized() string {
	if (picker.isRange && len(picker.value) != 2) || len(picker.value) == 0 {
		return ""
	}
	parts := make([]string, len(picker.value))
	for index, date := range picker.value {
		parts[index] = date.Format(isoLayout)
	}
	return strings.Join(parts, "/")
}

// engineValue is the value the behaviour starts with.
func (picker *RootComponent) engineValue() any {
	if picker.isRange {
		parts := make([]string, len(picker.value))
		for index, date := range picker.value {
			parts[index] = date.Format(isoLayout)
		}
		return parts
	}
	return picker.serialized()
}

// calendarSize is the calendar size matching the picker's; calendars have
// no extra small size.
func (picker *RootComponent) calendarSize() calendar.Size {
	switch picker.size {
	case SizeXs, SizeSm:
		return calendar.SizeSm
	case SizeLg:
		return calendar.SizeLg
	default:
		return calendar.SizeMd
	}
}

// chooseLabel names the button and the panel that choose the date, or
// the dates of a range.
func (picker *RootComponent) chooseLabel() i18n.Phrase {
	if picker.isRange {
		return messages.Messages.ChooseDates()
	}
	return messages.Messages.ChooseDate()
}
