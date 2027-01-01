package datepicker

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/calendar"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"slices"
	"time"
)

// Label shows a label above the inputs and names them with it.
func (picker *RootComponent) Label(text string) *RootComponent {
	picker.label = text
	picker.update()
	return picker
}

// Range lets the user choose a start and an end date, in two inputs and
// in the calendar.
func (picker *RootComponent) Range() *RootComponent {
	picker.isRange = true
	picker.update()
	return picker
}

// DefaultValue chooses a date when the page loads.
func (picker *RootComponent) DefaultValue(date time.Time) *RootComponent {
	picker.value = []time.Time{date}
	picker.update()
	return picker
}

// DefaultRange chooses a range when the page loads. It also turns on
// Range.
func (picker *RootComponent) DefaultRange(start time.Time, end time.Time) *RootComponent {
	if end.Before(start) {
		start, end = end, start
	}
	picker.value = []time.Time{start, end}
	picker.isRange = true
	picker.update()
	return picker
}

// Today sets the day the calendar marks as today, and opens on when
// nothing is chosen; the server's current date when not set.
func (picker *RootComponent) Today(date time.Time) *RootComponent {
	picker.today = date
	picker.update()
	return picker
}

// Min keeps days before date from being chosen.
func (picker *RootComponent) Min(date time.Time) *RootComponent {
	picker.min = date
	picker.update()
	return picker
}

// Max keeps days after date from being chosen.
func (picker *RootComponent) Max(date time.Time) *RootComponent {
	picker.max = date
	picker.update()
	return picker
}

// DisabledWeekdays keeps every one of these weekdays from being picked in
// the calendar.
func (picker *RootComponent) DisabledWeekdays(weekdays ...time.Weekday) *RootComponent {
	picker.disabledWeekdays = slices.Clone(weekdays)
	picker.update()
	return picker
}

// DisabledDates keeps these dates from being picked in the calendar.
func (picker *RootComponent) DisabledDates(dates ...time.Time) *RootComponent {
	picker.disabledDates = slices.Clone(dates)
	picker.update()
	return picker
}

// Locale sets the calendar's month and weekday names and first day of the
// week; those of the page's language when not set.
func (picker *RootComponent) Locale(locale calendar.Locale) *RootComponent {
	picker.locale = locale
	picker.localeChosen = true
	picker.update()
	return picker
}

// Order sets the order of the day, month and year in the inputs; the
// order the page's language writes a date in when not set.
func (picker *RootComponent) Order(order Order) *RootComponent {
	picker.order = order
	picker.update()
	return picker
}

// Presets offers dates, or ranges, as buttons beside the calendar.
func (picker *RootComponent) Presets(presets ...Preset) *RootComponent {
	picker.presets = slices.Clone(presets)
	picker.update()
	return picker
}

// Placement sets where the calendar opens, relative to the inputs.
func (picker *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	picker.placement = placement
	picker.update()
	return picker
}

// Disabled keeps the picker from being changed or focused, and leaves its
// value out of forms.
func (picker *RootComponent) Disabled() *RootComponent {
	picker.disabled = true
	picker.update()
	return picker
}

// Required marks the date as needed before the form is sent.
func (picker *RootComponent) Required() *RootComponent {
	picker.required = true
	picker.update()
	return picker
}

// Invalid marks the value as rejected, for styling and assistive
// technology.
func (picker *RootComponent) Invalid() *RootComponent {
	picker.invalid = true
	picker.update()
	return picker
}

// Variant sets the look of the inputs.
func (picker *RootComponent) Variant(variant Variant) *RootComponent {
	picker.variant = variant
	recipe.Set(picker.element, ui.KeyVariant, string(variant))
	picker.update()
	return picker
}

// Size sets the size of the inputs and the calendar.
func (picker *RootComponent) Size(size Size) *RootComponent {
	picker.size = size
	recipe.Set(picker.element, ui.KeySize, string(size))
	picker.update()
	return picker
}

// Palette sets the colours of the chosen days and the focus rings.
func (picker *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(picker.element, palette)
	return picker
}

// Element returns the date picker's element.
func (picker *RootComponent) Element() *element.HtmlElement { return picker.element }

// Component returns the date picker for utility styles.
func (picker *RootComponent) Component() *components.Comp {
	return &components.Comp{El: picker.element}
}
