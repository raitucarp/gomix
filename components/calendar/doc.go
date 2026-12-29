// Package calendar renders a month calendar to pick a date or a range of
// dates from: Chakra UI's DatePicker calendar, Open UI's date picker and
// the WAI-ARIA date picker grid.
//
// The month grid is rendered in Go: six weeks starting on the locale's
// first day of the week, with month and weekday names from the Locale, so
// the page is complete before any script runs. One day is in the tab
// order; the arrow keys move a day or a week, Page Up and Page Down change
// the month and Enter chooses. Range mode picks a start and an end; Min,
// Max, DisabledWeekdays and DisabledDates keep days from being chosen.
// Forms submit the chosen date, or the range as an ISO 8601 interval,
// through a hidden input named after the calendar.
//
//	Calendar("departure").
//		Month(2026, time.March).
//		DefaultValue(time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC)).
//		Min(time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)).
//		DisabledWeekdays(time.Sunday)
package calendar

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
