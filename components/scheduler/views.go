package scheduler

import (
	"strconv"

	"github.com/raitucarp/gomix/components/calendar"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// monthLimit is how many lines of events a day of the month view shows;
// the last says how many more there are when they do not fit.
const monthLimit = 3

// dayView lists the events of the day with their details, or says there
// are none.
func (scheduler *RootComponent) dayView() *element.HtmlElement {
	list := scheduler.eventList(scheduler.date, 0, true)
	if list == nil {
		empty := element.P(element.Translation(messages.Messages.NoEvents())).Element()
		recipe.Part(empty, partEmpty)
		return empty
	}
	list.AddAttribute("aria-labelledby", scheduler.headingIdentifier())
	return list
}

// weekView shows the week as a table: one column a day, headed by its
// name, holding its events.
func (scheduler *RootComponent) weekView(locale calendar.Locale) *element.HtmlElement {
	header := element.Tr().Element()
	row := element.Tr().Element()
	for _, day := range days(startOfWeek(scheduler.date, locale.FirstDayOfWeek), 7) {
		visible := locale.ShortWeekdays[day.Weekday()] + " " + strconv.Itoa(day.Day())
		heading := element.Th(scheduler.dayLabel(day, visible, locale.DayName(day), partDayNumber)).Scope(element.ScopeCol).Element()
		recipe.Part(heading, partWeekday)
		cell := element.Td().Element()
		recipe.Part(cell, partDay)
		if day.Equal(scheduler.today) {
			heading.AddAttributeBool(stateToday)
			cell.AddAttributeBool(stateToday)
		}
		if list := scheduler.eventList(day, 0, false); list != nil {
			cell.Children(list)
		}
		header.Children(heading)
		row.Children(cell)
	}
	return scheduler.table(header, row)
}

// monthView shows the month as a table of its weeks, with the days of the
// months either side that fill its first and last weeks.
func (scheduler *RootComponent) monthView(locale calendar.Locale) *element.HtmlElement {
	month := startOfMonth(scheduler.date)
	first := startOfWeek(month, locale.FirstDayOfWeek)

	header := element.Tr().Element()
	for _, day := range days(first, 7) {
		shown := element.Span(element.Text(locale.ShortWeekdays[day.Weekday()])).Element()
		shown.AddAttribute("aria-hidden", "true")
		read := element.Span(element.Text(locale.Weekdays[day.Weekday()])).Element()
		recipe.Part(read, partHiddenLabel)
		heading := element.Th(shown, read).Scope(element.ScopeCol).Element()
		recipe.Part(heading, partWeekday)
		header.Children(heading)
	}

	rows := []*element.HtmlElement{header}
	next := month.AddDate(0, 1, 0)
	for week := first; week.Before(next); week = week.AddDate(0, 0, 7) {
		row := element.Tr().Element()
		for _, day := range days(week, 7) {
			cell := element.Td(scheduler.dayLabel(day, strconv.Itoa(day.Day()), locale.DayName(day), partDayNumber)).Element()
			recipe.Part(cell, partDay)
			if day.Month() != month.Month() {
				cell.AddAttributeBool(stateOutside)
			}
			if day.Equal(scheduler.today) {
				cell.AddAttributeBool(stateToday)
			}
			if list := scheduler.eventList(day, monthLimit, false); list != nil {
				cell.Children(list)
			}
			row.Children(cell)
		}
		rows = append(rows, row)
	}
	return scheduler.table(rows[0], rows[1:]...)
}

// table puts a header row and body rows in a table named by the
// scheduler's heading.
func (scheduler *RootComponent) table(header *element.HtmlElement, rows ...*element.HtmlElement) *element.HtmlElement {
	body := element.TBody().Element()
	for _, row := range rows {
		body.Children(row)
	}
	table := element.Table(element.THead(header), body).Element()
	table.AddAttribute("aria-labelledby", scheduler.headingIdentifier())
	recipe.Part(table, partGrid)
	return table
}
