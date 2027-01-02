package scheduler

import (
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// EventComponent is an event of a scheduler.
type EventComponent struct {
	title    string
	start    time.Time
	end      time.Time
	allDay   bool
	palette  ui.Palette
	children []components.IsComponent
	address  string
	// detailed marks an event rendered again in the page's language,
	// whose children were rendered the first time and are kept.
	detailed bool
}

// Event is an event titled title from start to end, with children shown
// below its title in the day view. An end before the start is taken as
// the start.
func Event(title string, start, end time.Time, children ...components.IsComponent) *EventComponent {
	if end.Before(start) {
		end = start
	}
	return &EventComponent{title: title, start: start, end: end, children: children}
}

// AllDay makes the event fill its days rather than a time of day.
func (event *EventComponent) AllDay() *EventComponent {
	event.allDay = true
	return event
}

// Palette colours the event.
func (event *EventComponent) Palette(palette ui.Palette) *EventComponent {
	event.palette = palette
	return event
}

// Link makes the event's title a link to address, such as its own page.
func (event *EventComponent) Link(address string) *EventComponent {
	event.address = address
	return event
}

// occurs reports whether the event takes place on the day that starts at
// day.
func (event *EventComponent) occurs(day time.Time) bool {
	next := day.AddDate(0, 0, 1)
	if event.allDay {
		return !startOfDay(event.end, day.Location()).Before(day) && startOfDay(event.start, day.Location()).Before(next)
	}
	if event.end.Equal(event.start) {
		return !event.start.Before(day) && event.start.Before(next)
	}
	return event.start.Before(next) && event.end.After(day)
}

// startsOn reports whether the event begins on the day that starts at
// day.
func (event *EventComponent) startsOn(day time.Time) bool {
	return startOfDay(event.start, day.Location()).Equal(day)
}

// heading renders the event's title, a link when it has an address.
func (event *EventComponent) heading() *element.HtmlElement {
	heading := element.Span(element.Text(event.title)).Element()
	if event.address != "" {
		heading.ChangeTagName("a")
		heading.AddAttribute("href", event.address)
	}
	recipe.Part(heading, partEventTitle)
	return heading
}
