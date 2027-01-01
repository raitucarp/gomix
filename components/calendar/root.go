package calendar

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"strconv"
	"time"
)

// RootComponent is a calendar: a header with the month and buttons to
// change it, the grid of days and the hidden input that submits the
// chosen date.
type RootComponent struct {
	element      *element.HtmlElement
	heading      *element.HtmlElement
	previous     *element.HtmlElement
	next         *element.HtmlElement
	grid         *element.HtmlElement
	weekdays     []*element.HtmlElement
	cells        []*element.HtmlElement
	days         []*element.HtmlElement
	hiddenInputs *element.HtmlElement
	name         string
	identifier   string
	// locale is the locale Locale chose; without one, the calendar takes
	// the locale of the language it is rendered in.
	locale       Locale
	localeChosen bool
	// firstDayOfWeek is the day FirstDayOfWeek chose, over the locale's.
	firstDayOfWeek time.Weekday
	firstDayChosen bool
	// language is the language a page renders the calendar in, once its
	// localizer runs; until then the calendar reads in English.
	language    i18n.Language
	unsubmitted bool
	month       time.Time
	today       time.Time
	value       []time.Time
	monthChosen bool
	options     engineOptions
}

// Root renders a calendar showing the current month. name is the field
// name forms submit the chosen date under; it also gives the calendar's
// elements their ids, so it must be unique on the page.
func Root(name string) *RootComponent {
	calendar := &RootComponent{
		element:      element.Div().Element(),
		heading:      element.Div().Element(),
		previous:     element.Button(glyph.Render(ui.GlyphChevronLeft)).Type(element.ButtonTypeButton).Element(),
		next:         element.Button(glyph.Render(ui.GlyphChevronRight)).Type(element.ButtonTypeButton).Element(),
		grid:         element.Table().Element(),
		hiddenInputs: element.Div().Element(),
		name:         name,
		identifier:   identifier(name),
		locale:       English,
		today:        day(time.Now()),
	}
	calendar.month = calendar.today
	recipe.Part(calendar.element, ui.RootPart)
	rootBinding.Bind(calendar.element)
	id := calendar.identifier

	header := element.Div().Element()
	recipe.Part(header, partHeader)
	recipe.Part(calendar.previous, partPrevious)
	calendar.previous.AriaLabelTranslation(messages.Messages.PreviousMonth())
	previousBinding.Bind(calendar.previous)
	recipe.Part(calendar.heading, partHeading)
	calendar.heading.Id(element.ElementIdentifier(id + "-heading"))
	calendar.heading.AriaLivePolite()
	headingBinding.Bind(calendar.heading)
	recipe.Part(calendar.next, partNext)
	calendar.next.AriaLabelTranslation(messages.Messages.NextMonth())
	nextBinding.Bind(calendar.next)
	header.Children(calendar.previous, calendar.heading, calendar.next)

	recipe.Part(calendar.grid, partGrid)
	calendar.grid.Id(element.ElementIdentifier(id))
	calendar.grid.RoleGrid()
	calendar.grid.AriaLabelledBy(element.ElementIdentifier(id + "-heading"))
	headRow := element.Tr().Element()
	for range 7 {
		weekday := element.Th().Element()
		recipe.Part(weekday, partWeekday)
		weekday.AddAttribute("scope", "col")
		calendar.weekdays = append(calendar.weekdays, weekday)
		headRow.Children(weekday)
	}
	body := element.TBody().Element()
	for week := range 6 {
		row := element.Tr().Element()
		recipe.Part(row, partWeek)
		for weekday := range 7 {
			cell := element.Td().Element()
			recipe.Part(cell, partCell)
			cell.RoleGridCell()
			cell.AddAttribute("data-index", strconv.Itoa(week*7+weekday))
			cellBinding.Bind(cell)
			button := element.Button().Type(element.ButtonTypeButton).Element()
			recipe.Part(button, partDay)
			button.AddAttribute("data-index", strconv.Itoa(week*7+weekday))
			dayBinding.Bind(button)
			cell.Children(button)
			row.Children(cell)
			calendar.cells = append(calendar.cells, cell)
			calendar.days = append(calendar.days, button)
		}
		body.Children(row)
	}
	calendar.grid.Children(element.THead(headRow), body)

	recipe.Part(calendar.hiddenInputs, partHiddenInputs)
	calendar.hiddenInputs.AddAttribute("data-name", name)
	calendar.hiddenInputs.Hidden()
	hiddenInputsBinding.Bind(calendar.hiddenInputs)

	calendar.element.Children(header, calendar.grid, calendar.hiddenInputs)
	calendar.update()
	return calendar
}
