package notification_center

import (
	"strconv"

	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// Arrived renders a new notification as the stream sends it: the item,
// which goes to the top of the list, with the new unread count and the
// announcement of its title, which go in place of their own.
func (center *RootComponent) Arrived(item *ItemComponent, unread int) *element.HtmlElement {
	announcement := element.Div(element.Translation(messages.Messages.NewNotification(item.title))).Element()
	announcement.Id(element.ElementIdentifier(center.identifier + suffixStatus))
	htmx.Htmx(announcement).SwapOutOfBand(htmx.SwapInnerHTML)
	return element.Fragment(item.element, center.UnreadChanged(unread), announcement).Element()
}

// UnreadChanged renders the unread count alone, for a stream to send when
// notifications are read elsewhere; it goes in place of the count.
func (center *RootComponent) UnreadChanged(unread int) *element.HtmlElement {
	count := element.Span().Element()
	count.Id(element.ElementIdentifier(center.identifier + suffixCount))
	fillCount(count, unread)
	htmx.Htmx(count).SwapOutOfBand(htmx.SwapInnerHTML)
	return count
}

// fillCount writes an unread count: the number for the eye, and the
// whole phrase for assistive technology. No unread notifications write
// nothing.
func fillCount(count *element.HtmlElement, unread int) {
	node := count.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	if unread <= 0 {
		return
	}
	number := element.Span(element.Text(strconv.Itoa(unread))).Element()
	recipe.Part(number, partCountNumber)
	number.AriaHidden(true)
	said := element.Span(element.Translation(messages.Messages.UnreadNotifications(unread))).Element()
	recipe.Part(said, partCountPhrase)
	count.Children(number, said)
}
