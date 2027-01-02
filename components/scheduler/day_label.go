package scheduler

import (
	"time"

	"github.com/raitucarp/gomix/element"
)

// dayLabel shows visible, a short name such as "Mo 2", and gives
// assistive technology the day's full name in its place. It links to the
// day view of day when the scheduler has an address for it.
func (scheduler *RootComponent) dayLabel(day time.Time, visible, full, part string) *element.HtmlElement {
	shown := element.Span(element.Text(visible)).Element()
	shown.AddAttribute("aria-hidden", "true")
	read := element.Span(element.Text(full)).Element()
	recipe.Part(read, partHiddenLabel)

	var label *element.HtmlElement
	if address, found := scheduler.links.to(ViewDay, day); found {
		label = element.A(shown, read).Href(address).Element()
	} else {
		label = element.Span(shown, read).Element()
	}
	recipe.Part(label, part)
	if day.Equal(scheduler.today) {
		label.AddAttribute("aria-current", "date")
	}
	return label
}
