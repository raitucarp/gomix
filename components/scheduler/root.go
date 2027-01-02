package scheduler

import (
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/calendar"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// RootComponent is a scheduler.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	events     []*EventComponent
	view       View
	date       time.Time
	today      time.Time
	firstDay   *time.Weekday
	links      *links
	// language is the page's, once the scheduler is rendered in it.
	language i18n.Language
}

// Root renders a scheduler of events: the week of today until View and
// Date choose another view and day.
func Root(events ...*EventComponent) *RootComponent {
	now := time.Now()
	today := startOfDay(now, now.Location())
	scheduler := &RootComponent{
		element: element.Div().Element(), identifier: defaultIdentifier,
		events: events, view: ViewWeek, date: today, today: today,
	}
	scheduler.update()
	return scheduler
}

// View chooses the day, week or month view.
func (scheduler *RootComponent) View(view View) *RootComponent {
	scheduler.view = view
	scheduler.update()
	return scheduler
}

// Date chooses the day shown, or the week or month it falls in.
func (scheduler *RootComponent) Date(date time.Time) *RootComponent {
	scheduler.date = startOfDay(date, date.Location())
	scheduler.update()
	return scheduler
}

// Today marks the day as today; the day the page is rendered unless set.
func (scheduler *RootComponent) Today(date time.Time) *RootComponent {
	scheduler.today = startOfDay(date, scheduler.date.Location())
	scheduler.update()
	return scheduler
}

// FirstDayOfWeek starts the weeks on weekday, whatever the page's
// language starts them on.
func (scheduler *RootComponent) FirstDayOfWeek(weekday time.Weekday) *RootComponent {
	scheduler.firstDay = &weekday
	scheduler.update()
	return scheduler
}

// LinkTo gives the toolbar its links: address writes the address of a
// view at a date, which the server renders. Without it the scheduler has
// no links to move through time.
func (scheduler *RootComponent) LinkTo(address func(view View, date time.Time) string) *RootComponent {
	scheduler.links = collectLinks(address, scheduler.view, scheduler.date, scheduler.today)
	scheduler.update()
	return scheduler
}

// locale is the locale the scheduler renders in: that of the page's
// language, with the first day of the week chosen, if any.
func (scheduler *RootComponent) locale() calendar.Locale {
	locale := calendar.English
	if scheduler.language != "" {
		locale = calendar.ForLanguage(scheduler.language)
	}
	if scheduler.firstDay != nil {
		locale.FirstDayOfWeek = *scheduler.firstDay
	}
	return locale
}

// update renders the scheduler again in its own element.
func (scheduler *RootComponent) update() {
	if scheduler.links != nil && scheduler.links.address != nil {
		scheduler.links = collectLinks(scheduler.links.address, scheduler.view, scheduler.date, scheduler.today)
	}
	removeChildren(scheduler.element)
	recipe.Part(scheduler.element, ui.RootPart)
	scheduler.element.AddAttribute("id", scheduler.identifier)
	recipe.Set(scheduler.element, keyView, string(scheduler.view))
	locale := scheduler.locale()
	scheduler.element.Children(scheduler.toolbar(locale))
	switch scheduler.view {
	case ViewDay:
		scheduler.element.Children(scheduler.dayView())
	case ViewMonth:
		scheduler.element.Children(scheduler.monthView(locale))
	default:
		scheduler.element.Children(scheduler.weekView(locale))
	}
	scheduler.followLanguage()
}

// removeChildren empties target.
func removeChildren(target *element.HtmlElement) {
	node := target.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
}

// Element returns the scheduler's element.
func (scheduler *RootComponent) Element() *element.HtmlElement { return scheduler.element }

// Component returns the scheduler for utility styles.
func (scheduler *RootComponent) Component() *components.Comp {
	return &components.Comp{El: scheduler.element}
}
