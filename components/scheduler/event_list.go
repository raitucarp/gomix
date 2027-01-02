package scheduler

import (
	"time"

	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// eventList lists the events of day, or returns nil when it has none.
// It shows at most limit of them, all of them when limit is 0, and links
// to the day for the others.
func (scheduler *RootComponent) eventList(day time.Time, limit int, detailed bool) *element.HtmlElement {
	found := on(scheduler.events, day)
	if len(found) == 0 {
		return nil
	}
	list := element.Ul().Element()
	recipe.Part(list, partEvents)
	hidden := 0
	if limit > 0 && len(found) > limit {
		hidden = len(found) - limit + 1
		found = found[:limit-1]
	}
	for _, index := range found {
		list.Children(scheduler.eventItem(index, day, detailed))
	}
	if hidden > 0 {
		list.Children(element.Li(scheduler.moreEvents(day, hidden)))
	}
	return list
}

// moreEvents says how many more events day has than its cell shows, as
// a link to the day when the scheduler has an address for it.
func (scheduler *RootComponent) moreEvents(day time.Time, count int) *element.HtmlElement {
	more := element.Span().Element()
	if address, found := scheduler.links.to(ViewDay, day); found {
		more = element.A().Href(address).Element()
	}
	more.Children(element.Translation(messages.Messages.MoreEvents(count)))
	recipe.Part(more, partMore)
	return more
}
