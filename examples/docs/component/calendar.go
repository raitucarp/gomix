package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Calendar",
		Summary:     "A month grid to pick a date, or a range of dates, from.",
		AlsoKnownAs: []string{"Date grid", "Month view", "Date picker grid (WAI-ARIA)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCalendar),
			Demonstrate("Range", rangeCalendar),
			Demonstrate("Unavailable days", unavailableDaysCalendar),
			Demonstrate("Locales and first day of the week", localeCalendars),
			Demonstrate("Variants", calendarVariants),
			Demonstrate("Sizes", calendarSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Calendar", "div", "Holds the header, the grid of days and the hidden input that submits the chosen date."),
			Anatomy("Header", "div", "The month and year, between the previous and next month buttons."),
			Anatomy("Grid", "table", "Six weeks of day buttons under the weekday names, starting on the locale's first day of the week."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Left, Arrow Right", "Moves focus to the previous or next day."),
			Keystroke("Arrow Up, Arrow Down", "Moves focus to the same day of the previous or next week."),
			Keystroke("Home, End", "Moves focus to the first or last day of the week."),
			Keystroke("Page Up, Page Down", "Moves focus to the same day of the previous or next month."),
			Keystroke("Shift + Page Up, Shift + Page Down", "Moves focus to the same day of the previous or next year."),
			Keystroke("Enter, Space", "Chooses the focused day; in a range, the first choice starts it and the second ends it."),
		},
		Accessibility: []string{
			"The grid is a table with role grid, labelled by the month heading, which is announced politely when the month changes.",
			"Weekday headers carry the full weekday name in abbr; every day button is named in full, such as Thursday, 5 March 2026, and today carries aria-current date.",
			"One day is in the tab order; unavailable days carry aria-disabled and stay focusable, so the keyboard can move past them.",
			"The month is rendered in Go with month and weekday names from the locale, so the calendar is complete before any script runs.",
		},
	})
}

func basicCalendar() IsComponent {
	return Calendar("appointment").
		Month(2026, time.March).
		DefaultValue(time.Date(2026, time.March, 12, 0, 0, 0, 0, time.UTC))
}

func rangeCalendar() IsComponent {
	return Calendar("holiday").
		Month(2026, time.July).
		DefaultRange(
			time.Date(2026, time.July, 6, 0, 0, 0, 0, time.UTC),
			time.Date(2026, time.July, 10, 0, 0, 0, 0, time.UTC),
		)
}

func unavailableDaysCalendar() IsComponent {
	return Calendar("delivery").
		Month(2026, time.March).
		Min(time.Date(2026, time.March, 4, 0, 0, 0, 0, time.UTC)).
		Max(time.Date(2026, time.March, 27, 0, 0, 0, 0, time.UTC)).
		DisabledWeekdays(time.Saturday, time.Sunday).
		DisabledDates(time.Date(2026, time.March, 19, 0, 0, 0, 0, time.UTC))
}

func localeCalendars() IsComponent {
	return Div(
		Calendar("german").Month(2026, time.March).Locale(CalendarGerman).SizeSmall(),
		Calendar("japanese").Month(2026, time.March).Locale(CalendarJapanese).SizeSmall(),
		Calendar("saturday").Month(2026, time.March).FirstDayOfWeek(time.Saturday).HideOutsideDays().SizeSmall(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(8))
}

func calendarVariants() IsComponent {
	return Div(
		weekCalendar("solid").VariantSolid(),
		weekCalendar("subtle").VariantSubtle(),
		weekCalendar("outline").VariantOutline(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(8))
}

func calendarSizes() IsComponent {
	return Div(
		weekCalendar("small").SizeSmall(),
		weekCalendar("medium").SizeMedium(),
		weekCalendar("large").SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(8))
}

// weekCalendar is the calendar the examples above restyle; name keeps
// each one's ids apart.
func weekCalendar(name string) *CalendarRootComponent {
	return Calendar("calendar-"+name).
		Month(2026, time.March).
		DefaultValue(time.Date(2026, time.March, 18, 0, 0, 0, 0, time.UTC))
}
