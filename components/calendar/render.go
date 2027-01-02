package calendar

import (
	"github.com/raitucarp/gomix/element"
	"slices"
	"strings"
	"time"
)

// update renders the visible month, its days' states and the hidden input
// for the first paint, and gives the root its behaviour with the current
// options.
func (calendar *RootComponent) update() {
	locale := calendar.shownLocale()
	removeChildren(calendar.heading)
	calendar.heading.Children(element.Text(locale.heading(calendar.month)))
	for column, weekday := range calendar.weekdays {
		day := time.Weekday((int(locale.FirstDayOfWeek) + column) % 7)
		removeChildren(weekday)
		weekday.AddAttribute("abbr", locale.Weekdays[day])
		weekday.Children(element.Text(locale.ShortWeekdays[day]))
	}

	focused := calendar.focused()
	start := gridStart(calendar.month, locale.FirstDayOfWeek)
	for index, button := range calendar.days {
		date := start.AddDate(0, 0, index)
		state := calendar.dayState(date)
		removeChildren(button)
		button.Children(element.Text(locale.decimal(date.Day())))
		button.AddAttribute("data-date", iso(date))
		button.AriaLabel(locale.label(date))
		button.TabIndex(-1)
		if date.Equal(focused) {
			button.TabIndex(0)
		}
		for _, attribute := range []string{"aria-disabled", "data-disabled", "aria-current", "data-today", "data-outside-month", "data-selected", "data-range-start", "data-range-end", "data-in-range"} {
			button.RemoveAttribute(attribute)
		}
		if state.disabled {
			button.AriaDisabled()
			button.AddAttributeBool("data-disabled")
		}
		if date.Equal(calendar.today) {
			button.AriaCurrentDate()
			button.AddAttributeBool("data-today")
		}
		if date.Month() != calendar.month.Month() {
			button.AddAttributeBool("data-outside-month")
		}
		// A fixed order, so the page renders the same bytes on every build.
		for _, flag := range []struct {
			attribute string
			set       bool
		}{
			{"data-selected", state.selected},
			{"data-range-start", state.rangeStart},
			{"data-range-end", state.rangeEnd},
			{"data-in-range", state.inRange},
		} {
			if flag.set {
				button.AddAttributeBool(flag.attribute)
			}
		}
		if state.selected {
			calendar.cells[index].AriaSelected()
		} else {
			calendar.cells[index].AriaNotSelected()
		}
	}
	calendar.previous.RemoveAttribute("disabled")
	if calendar.options.Min != "" && iso(firstOfMonth(calendar.month).AddDate(0, 0, -1)) < calendar.options.Min {
		calendar.previous.AddAttributeBool("disabled")
	}
	calendar.next.RemoveAttribute("disabled")
	if calendar.options.Max != "" && iso(firstOfMonth(calendar.month).AddDate(0, 1, 0)) > calendar.options.Max {
		calendar.next.AddAttributeBool("disabled")
	}

	removeChildren(calendar.hiddenInputs)
	if submitted := calendar.submitted(); submitted != "" {
		calendar.hiddenInputs.Children(element.Input().TypeHidden().Name(calendar.name).Value(submitted))
	}

	calendar.options.Month = calendar.month.Format(monthLayout)
	calendar.options.Focused = iso(focused)
	calendar.options.Today = iso(calendar.today)
	calendar.options.FirstDay = locale.FirstDayOfWeek
	calendar.options.Months = locale.Months
	calendar.options.MonthsInDates = locale.datesMonths()
	calendar.options.Weekdays = locale.Weekdays
	calendar.options.MonthPattern = locale.monthPattern()
	calendar.options.DayPattern = locale.dayPattern()
	calendar.options.Digits = locale.digits()
	calendar.options.Value = calendar.engineValue()
	calendar.grid.RemoveAttribute("aria-multiselectable")
	if calendar.options.Range {
		calendar.grid.AriaMultiselectable()
	}
	calendar.element.AddAttribute("data-mode", map[bool]string{true: "range", false: "single"}[calendar.options.Range])
	calendarData.Attach(calendar.element, calendar.options)
	calendar.followLanguage()
}

// dayStateOf is how a day renders.
type dayStateOf struct {
	disabled, selected, rangeStart, rangeEnd, inRange bool
}

// dayState works out how date renders.
func (calendar *RootComponent) dayState(date time.Time) dayStateOf {
	text := iso(date)
	state := dayStateOf{
		disabled: (calendar.options.Min != "" && text < calendar.options.Min) ||
			(calendar.options.Max != "" && text > calendar.options.Max) ||
			slices.Contains(calendar.options.DisabledDates, text) ||
			slices.Contains(calendar.options.DisabledWeekdays, date.Weekday()),
	}
	for _, chosen := range calendar.value {
		if chosen.Equal(date) {
			state.selected = true
		}
	}
	if calendar.options.Range && len(calendar.value) == 2 {
		state.rangeStart = date.Equal(calendar.value[0])
		state.rangeEnd = date.Equal(calendar.value[1])
		state.inRange = !date.Before(calendar.value[0]) && !date.After(calendar.value[1])
	}
	return state
}

// focused is the day in the tab order: the first chosen day shown, else
// today if shown, else the month's first day.
func (calendar *RootComponent) focused() time.Time {
	for _, chosen := range calendar.value {
		if sameMonth(chosen, calendar.month) {
			return chosen
		}
	}
	if sameMonth(calendar.today, calendar.month) {
		return calendar.today
	}
	return firstOfMonth(calendar.month)
}

// submitted is what the hidden input submits: the date, or the range as
// an ISO 8601 interval.
func (calendar *RootComponent) submitted() string {
	if calendar.options.Range && len(calendar.value) != 2 {
		return ""
	}
	parts := make([]string, len(calendar.value))
	for index, date := range calendar.value {
		parts[index] = iso(date)
	}
	return strings.Join(parts, "/")
}

// engineValue is the value the behaviour starts with.
func (calendar *RootComponent) engineValue() any {
	if calendar.options.Range {
		parts := make([]string, len(calendar.value))
		for index, date := range calendar.value {
			parts[index] = iso(date)
		}
		return parts
	}
	if len(calendar.value) == 0 {
		return nil
	}
	return iso(calendar.value[0])
}

// sameMonth reports whether two dates fall in the same month of the same
// year.
func sameMonth(first time.Time, second time.Time) bool {
	return first.Year() == second.Year() && first.Month() == second.Month()
}

// firstOfMonth is the first day of date's month.
func firstOfMonth(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC)
}
