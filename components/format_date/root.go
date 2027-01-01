package formatdate

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"time"
)

// RootComponent is a date and time written for a locale.
type RootComponent struct {
	element   *element.HtmlElement
	moment    time.Time
	locale    Locale
	dateStyle DateStyle
	timeStyle TimeStyle
	location  *time.Location
	relative  bool
	base      *time.Time
	numeric   Numeric
	refresh   refresh
}

// Root renders moment as text in a time element whose datetime attribute
// keeps the instant. It writes the date in medium style, in moment's own
// time zone, for the language of the page it is rendered in.
func Root(moment time.Time) *RootComponent {
	element := element.Time(element.Text("")).Element()
	recipe.Part(element, ui.RootPart)
	return &RootComponent{
		element: element, moment: moment,
		dateStyle: DateStyleMedium, timeStyle: TimeStyleNone, numeric: NumericAuto,
	}
}

// Locale formats the date for locale. Without one, the date is written
// for the language of the page it is rendered in.
func (date *RootComponent) Locale(locale Locale) *RootComponent {
	date.locale = locale
	return date
}

// DateStyle sets how much of the date is written.
func (date *RootComponent) DateStyle(style DateStyle) *RootComponent {
	date.dateStyle = style
	return date
}

// TimeStyle sets how much of the time of day is written. None is the
// default.
func (date *RootComponent) TimeStyle(style TimeStyle) *RootComponent {
	date.timeStyle = style
	return date
}

// TimeZone writes the date as it is in location rather than in the time
// zone of the moment.
func (date *RootComponent) TimeZone(location *time.Location) *RootComponent {
	date.location = location
	return date
}

// Relative writes the date as a time relative to now, such as "3 hours
// ago" or "tomorrow", with the full date as its title.
func (date *RootComponent) Relative() *RootComponent {
	date.relative = true
	return date
}

// RelativeTo writes the date as a time relative to base instead of now.
func (date *RootComponent) RelativeTo(base time.Time) *RootComponent {
	date.relative = true
	date.base = &base
	return date
}

// Numeric sets whether a relative time may use words such as
// "yesterday".
func (date *RootComponent) Numeric(numeric Numeric) *RootComponent {
	date.numeric = numeric
	return date
}

// Tabular gives every digit the same width, so dates line up in columns.
func (date *RootComponent) Tabular() *RootComponent {
	recipe.Set(date.element, keyTabular, "true")
	return date
}

// String returns the formatted date.
func (date *RootComponent) String() string {
	if date.relative {
		return writeRelative(spanBetween(date.moment, date.relativeBase()), date.numeric, resolve(date.locale), calendars[resolve(date.locale)])
	}
	return date.absolute(date.dateStyle, date.timeStyle)
}

// Element returns the date's element, its text formatted.
func (date *RootComponent) Element() *element.HtmlElement {
	date.element.GetNode().FirstChild.Data = date.String()
	date.element.AddAttribute("datetime", date.machineValue())
	if date.relative {
		date.element.AddAttribute("title", date.absolute(DateStyleFull, TimeStyleShort))
	}
	date.followLanguage()
	return date.element
}

// Component returns the date for utility styles.
func (date *RootComponent) Component() *components.Comp { return &components.Comp{El: date.Element()} }
