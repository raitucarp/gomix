package scheduler

import (
	"strconv"
	"time"

	formatdate "github.com/raitucarp/gomix/components/format_date"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// eventAttribute marks the detail of an event by the event's index, so
// the scheduler keeps it when it is rendered again in the page's
// language.
const eventAttribute = "data-event"

// eventItem renders the event on day: its title and when it takes place,
// and, when detailed, its children.
func (scheduler *RootComponent) eventItem(index int, day time.Time, detailed bool) *element.HtmlElement {
	event := scheduler.events[index]
	item := element.Li(event.heading(), scheduler.when(event)).Element()
	recipe.Part(item, partEvent)
	if event.palette != "" {
		ui.SetPalette(item, event.palette)
	}
	if event.allDay {
		item.AddAttributeBool(stateAllDay)
	}
	if event.start.Before(day) {
		item.AddAttributeBool(stateContinued)
	}
	if detailed && (len(event.children) > 0 || event.detailed) {
		detail := element.Div().Element()
		detail.AddAttribute(eventAttribute, strconv.Itoa(index))
		recipe.Part(detail, partEventDetail)
		for _, child := range event.children {
			detail.Children(child.Element())
		}
		item.Children(detail)
	}
	return item
}

// when writes when the event takes place, in the page's language: all
// day, its start and end times, or its start and end dates and times
// when it runs over several days.
func (scheduler *RootComponent) when(event *EventComponent) *element.HtmlElement {
	span := element.Span().Element()
	recipe.Part(span, partEventTime)
	if event.allDay {
		span.Children(element.Translation(messages.Messages.AllDay()))
		return span
	}
	location := scheduler.date.Location()
	dateStyle := formatdate.DateStyleNone
	if !startOfDay(event.start, location).Equal(startOfDay(event.end, location)) {
		dateStyle = formatdate.DateStyleMedium
	}
	moment := func(at time.Time) *element.HtmlElement {
		return formatdate.Root(at).DateStyle(dateStyle).TimeStyle(formatdate.TimeStyleShort).TimeZone(location).Element()
	}
	span.Children(moment(event.start))
	if !event.end.Equal(event.start) {
		span.Children(element.Text(" – "), moment(event.end))
	}
	return span
}
