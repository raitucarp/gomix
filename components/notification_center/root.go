package notification_center

import (
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/popover"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// NotificationEvent is the event a stream sends a new notification as:
// the markup of Arrived.
const NotificationEvent gomix.ServerEvent = "notification"

// RootComponent is a notification centre.
type RootComponent struct {
	element    *element.HtmlElement
	list       *element.HtmlElement
	header     *popover.HeaderComponent
	count      *element.HtmlElement
	identifier string
}

// Root renders a notification centre holding items, newest first.
// identifier names it, and must be unique on the page: the ids of its
// popover, list, count and live region start with it.
func Root(identifier string, items ...*ItemComponent) *RootComponent {
	bell := glyph.Render(ui.GlyphBell)
	bell.AriaHidden(true)
	name := element.Span(element.Translation(messages.Messages.Notifications())).Element()
	recipe.Part(name, partTriggerLabel)
	count := element.Span().Element()
	recipe.Part(count, partCount)
	count.Id(element.ElementIdentifier(identifier + suffixCount))

	list := element.Ul().Element()
	recipe.Part(list, partList)
	list.Id(element.ElementIdentifier(identifier + suffixList))
	for _, item := range items {
		list.Children(item.element)
	}
	empty := element.P(element.Translation(messages.Messages.NoNotifications())).Element()
	recipe.Part(empty, partEmpty)

	header := popover.Header(popover.Title(element.Translation(messages.Messages.Notifications())))
	panel := popover.Root(identifier,
		popover.Trigger(bell, name, count),
		popover.Content(header, popover.Body(list, empty)),
	).PlacementBottomEnd()

	status := element.Div().Element()
	recipe.Part(status, partStatus)
	status.Id(element.ElementIdentifier(identifier + suffixStatus))
	status.RoleStatus()
	status.AriaLive(element.AriaLivenessPolite)

	root := element.Div(panel, status).Element()
	recipe.Part(root, ui.RootPart)
	return &RootComponent{element: root, list: list, header: header, count: count, identifier: identifier}
}

// Unread shows how many notifications are unread on the bell, and says it
// with the bell's name.
func (center *RootComponent) Unread(count int) *RootComponent {
	fillCount(center.count, count)
	return center
}

// Stream connects the centre to the event stream at address: each
// NotificationEvent it sends puts a notification at the top of the list.
func (center *RootComponent) Stream(address string) *RootComponent {
	htmx.Htmx(center.element).ConnectEventStream(address)
	htmx.Htmx(center.list).SwapOnServerEvent(NotificationEvent).SwapAfterBegin()
	return center
}

// MarkAllReadAt adds a button to the list's header that posts to address
// to mark every notification as read.
func (center *RootComponent) MarkAllReadAt(address string) *RootComponent {
	mark := element.Form(
		button.Root(element.Translation(messages.Messages.MarkAllAsRead())).Type(button.TypeSubmit).VariantGhost().SizeXs(),
	).Element()
	mark.AddAttribute("method", "post")
	mark.AddAttribute("action", address)
	recipe.Part(mark, partMarkAll)
	center.header.Element().Children(mark)
	return center
}

// Element returns the centre's element.
func (center *RootComponent) Element() *element.HtmlElement { return center.element }

// Component returns the centre for utility styles.
func (center *RootComponent) Component() *components.Comp {
	return &components.Comp{El: center.element}
}
