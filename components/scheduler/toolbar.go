package scheduler

import (
	"time"

	"github.com/raitucarp/gomix/components/calendar"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// toolbar renders the heading that names the days shown and, when the
// scheduler has links, the links to the days before and after, to today
// and to the other views.
func (scheduler *RootComponent) toolbar(locale calendar.Locale) *element.HtmlElement {
	heading := element.H2(element.Text(scheduler.title(locale))).Element()
	heading.AddAttribute("id", scheduler.headingIdentifier())
	recipe.Part(heading, partHeading)
	toolbar := element.Div(heading).Element()
	recipe.Part(toolbar, partToolbar)
	if scheduler.links == nil {
		return toolbar
	}

	previous, next := steps(scheduler.view)
	navigation := element.Div().Element()
	recipe.Part(navigation, partNavigation)
	for _, link := range []struct {
		date   time.Time
		phrase i18n.Phrase
	}{
		{step(scheduler.view, scheduler.date, -1), previous},
		{scheduler.today, messages.Messages.Today()},
		{step(scheduler.view, scheduler.date, 1), next},
	} {
		if anchor := scheduler.link(scheduler.view, link.date, link.phrase); anchor != nil {
			navigation.Children(anchor)
		}
	}

	switcher := element.Div().Element()
	switcher.AddAttribute("role", "group")
	switcher.AttributeTranslation("aria-label", messages.Messages.CalendarView())
	recipe.Part(switcher, partViews)
	for _, view := range views {
		anchor := scheduler.link(view, scheduler.date, viewName(view))
		if anchor == nil {
			continue
		}
		if view == scheduler.view {
			anchor.AddAttribute("aria-current", "page")
		}
		switcher.Children(anchor)
	}
	toolbar.Children(navigation, switcher)
	return toolbar
}

// link renders a link to view at date that reads phrase, or nil when the
// scheduler has no address for it.
func (scheduler *RootComponent) link(view View, date time.Time, phrase i18n.Phrase) *element.HtmlElement {
	address, found := scheduler.links.to(view, date)
	if !found {
		return nil
	}
	anchor := element.A(element.Translation(phrase)).Href(address).Element()
	recipe.Part(anchor, partLink)
	return anchor
}

// title names the days a view shows: the day, the month or months of the
// week, or the month.
func (scheduler *RootComponent) title(locale calendar.Locale) string {
	switch scheduler.view {
	case ViewDay:
		return locale.DayName(scheduler.date)
	case ViewMonth:
		return locale.MonthTitle(scheduler.date)
	}
	first := startOfWeek(scheduler.date, locale.FirstDayOfWeek)
	last := first.AddDate(0, 0, 6)
	if first.Month() == last.Month() {
		return locale.MonthTitle(first)
	}
	return locale.MonthTitle(first) + " – " + locale.MonthTitle(last)
}

// steps names the links to the view before and after view.
func steps(view View) (previous, next i18n.Phrase) {
	switch view {
	case ViewDay:
		return messages.Messages.PreviousDay(), messages.Messages.NextDay()
	case ViewMonth:
		return messages.Messages.PreviousMonth(), messages.Messages.NextMonth()
	}
	return messages.Messages.PreviousWeek(), messages.Messages.NextWeek()
}

// viewName names view in the toolbar.
func viewName(view View) i18n.Phrase {
	switch view {
	case ViewDay:
		return messages.Messages.Day()
	case ViewMonth:
		return messages.Messages.Month()
	}
	return messages.Messages.Week()
}
