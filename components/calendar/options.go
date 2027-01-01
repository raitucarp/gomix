package calendar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"slices"
	"time"
)

// Month shows a month first, instead of the month of the chosen date or of
// today.
func (calendar *RootComponent) Month(year int, month time.Month) *RootComponent {
	calendar.month = time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	calendar.monthChosen = true
	calendar.update()
	return calendar
}

// Today sets the day marked as today, which is the server's current date
// when not set. Pages rendered for a user in another time zone, and tests,
// set it.
func (calendar *RootComponent) Today(date time.Time) *RootComponent {
	calendar.today = day(date)
	if !calendar.monthChosen && len(calendar.value) == 0 {
		calendar.month = calendar.today
	}
	calendar.update()
	return calendar
}

// DefaultValue chooses a date when the page loads, and shows its month
// unless Month chose another.
func (calendar *RootComponent) DefaultValue(date time.Time) *RootComponent {
	calendar.value = []time.Time{day(date)}
	calendar.showChosen()
	return calendar
}

// Range lets the user choose a start and an end date. Forms submit the
// range as an ISO 8601 interval, such as 2026-03-05/2026-03-09.
func (calendar *RootComponent) Range() *RootComponent {
	calendar.options.Range = true
	calendar.update()
	return calendar
}

// DefaultRange chooses a range when the page loads, and shows the month
// it starts in unless Month chose another. It also turns on Range.
func (calendar *RootComponent) DefaultRange(start time.Time, end time.Time) *RootComponent {
	first, last := day(start), day(end)
	if last.Before(first) {
		first, last = last, first
	}
	calendar.value = []time.Time{first, last}
	calendar.options.Range = true
	calendar.showChosen()
	return calendar
}

// showChosen shows the month of the first chosen date unless Month chose
// one.
func (calendar *RootComponent) showChosen() {
	if !calendar.monthChosen && len(calendar.value) > 0 {
		calendar.month = calendar.value[0]
	}
	calendar.update()
}

// Locale sets the month and weekday names and the first day of the week.
// When not set, they are those of the language of the page the calendar
// is rendered in, as ForLanguage gives them.
func (calendar *RootComponent) Locale(locale Locale) *RootComponent {
	calendar.locale = locale
	calendar.localeChosen = true
	calendar.update()
	return calendar
}

// FirstDayOfWeek starts the weeks on another day than the locale's.
func (calendar *RootComponent) FirstDayOfWeek(weekday time.Weekday) *RootComponent {
	calendar.firstDayOfWeek = weekday
	calendar.firstDayChosen = true
	calendar.update()
	return calendar
}

// Min keeps days before date from being chosen.
func (calendar *RootComponent) Min(date time.Time) *RootComponent {
	calendar.options.Min = iso(day(date))
	calendar.update()
	return calendar
}

// Max keeps days after date from being chosen.
func (calendar *RootComponent) Max(date time.Time) *RootComponent {
	calendar.options.Max = iso(day(date))
	calendar.update()
	return calendar
}

// DisabledWeekdays keeps every one of these weekdays from being chosen,
// such as the weekend.
func (calendar *RootComponent) DisabledWeekdays(weekdays ...time.Weekday) *RootComponent {
	calendar.options.DisabledWeekdays = weekdays
	calendar.update()
	return calendar
}

// DisabledDates keeps these dates from being chosen, such as holidays or
// booked days.
func (calendar *RootComponent) DisabledDates(dates ...time.Time) *RootComponent {
	calendar.options.DisabledDates = nil
	for _, date := range dates {
		text := iso(day(date))
		if !slices.Contains(calendar.options.DisabledDates, text) {
			calendar.options.DisabledDates = append(calendar.options.DisabledDates, text)
		}
	}
	calendar.update()
	return calendar
}

// HideOutsideDays leaves the days of the months before and after blank.
func (calendar *RootComponent) HideOutsideDays() *RootComponent {
	calendar.element.AddAttributeBool("data-hide-outside-days")
	return calendar
}

// Variant sets the look of the chosen days.
func (calendar *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(calendar.element, ui.KeyVariant, string(variant))
	return calendar
}

// Size sets the calendar's size.
func (calendar *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(calendar.element, ui.KeySize, string(size))
	return calendar
}

// Palette sets the colours of the chosen days and the focus ring.
func (calendar *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(calendar.element, palette)
	return calendar
}

// Element returns the calendar's element.
func (calendar *RootComponent) Element() *element.HtmlElement { return calendar.element }

// Component returns the calendar for utility styles.
func (calendar *RootComponent) Component() *components.Comp {
	return &components.Comp{El: calendar.element}
}
