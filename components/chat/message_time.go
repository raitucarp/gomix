package chat

import (
	"github.com/raitucarp/gomix/components/format_date"
	"github.com/raitucarp/gomix/element"
	"time"
)

// MessageTimeComponent is when a message was sent.
type MessageTimeComponent struct {
	date    *formatdate.RootComponent
	element *element.HtmlElement
}

// MessageTime renders the time of day moment, such as 3:04 PM, in a time
// element whose datetime attribute keeps the instant.
func MessageTime(moment time.Time) *MessageTimeComponent {
	return &MessageTimeComponent{date: formatdate.Root(moment).DateStyle(formatdate.DateStyleNone).TimeStyle(formatdate.TimeStyleShort)}
}

// Locale writes the time for locale, such as 15:04 in German. English is
// the default.
func (moment *MessageTimeComponent) Locale(locale formatdate.Locale) *MessageTimeComponent {
	moment.date.Locale(locale)
	return moment
}

// TimeZone writes the time as it is in location rather than in the time
// zone of the moment.
func (moment *MessageTimeComponent) TimeZone(location *time.Location) *MessageTimeComponent {
	moment.date.TimeZone(location)
	return moment
}

// Element returns the time's element.
func (moment *MessageTimeComponent) Element() *element.HtmlElement {
	if moment.element == nil {
		moment.element = element.Span().Element()
		messageRecipe.Part(moment.element, partTime)
		moment.element.Children(moment.date.Element())
	}
	return moment.element
}
