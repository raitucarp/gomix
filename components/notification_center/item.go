package notification_center

import (
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	formatdate "github.com/raitucarp/gomix/components/format_date"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one notification.
type ItemComponent struct {
	element *element.HtmlElement
	content *element.HtmlElement
	title   string
}

// Item renders a notification titled title, with children below the
// title.
func Item(title string, children ...components.IsComponent) *ItemComponent {
	heading := element.Span(element.Text(title)).Element()
	recipe.Part(heading, partItemTitle)
	content := element.Div(heading).Element()
	recipe.Part(content, partItemContent)
	for _, child := range children {
		content.Children(child.Element())
	}
	item := element.Li(content).Element()
	recipe.Part(item, partItem)
	return &ItemComponent{element: item, content: content, title: title}
}

// Unread marks the notification as not read yet.
func (item *ItemComponent) Unread() *ItemComponent {
	recipe.Set(item.element, keyUnread, on)
	return item
}

// At writes when the notification came, for the page's language.
func (item *ItemComponent) At(moment time.Time) *ItemComponent {
	when := formatdate.Root(moment).TimeStyle(formatdate.TimeStyleShort).Element()
	recipe.Part(when, partItemTime)
	item.content.Children(when)
	return item
}

// Link makes the notification's title a link to address.
func (item *ItemComponent) Link(address string) *ItemComponent {
	item.content.ChangeTagName("a")
	item.content.AddAttribute("href", address)
	return item
}

// MarkReadAt gives the notification a button that posts to address to
// mark it as read; give it to unread notifications.
func (item *ItemComponent) MarkReadAt(address string) *ItemComponent {
	mark := element.Form(
		button.Root(element.Translation(messages.Messages.MarkAsRead())).Type(button.TypeSubmit).VariantGhost().SizeXs(),
	).Element()
	mark.AddAttribute("method", "post")
	mark.AddAttribute("action", address)
	recipe.Part(mark, partItemAction)
	item.element.Children(mark)
	return item
}

// Element returns the notification's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }

// Component returns the notification for utility styles.
func (item *ItemComponent) Component() *components.Comp { return &components.Comp{El: item.element} }
