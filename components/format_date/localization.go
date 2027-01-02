package formatdate

import (
	"encoding/json"
	"time"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// dateLocalizer writes a date without a locale again for the language of
// the page.
const dateLocalizer element.Localizer = "format-date"

func init() {
	element.RegisterLocalizer(dateLocalizer, localize)
}

// localization is what a date without a locale is written again from:
// the moment in the time zone it is written in, with the zone's name, its
// styles, or, when relative, how far it is, and how the browser writes it
// again where it does.
type localization struct {
	Moment    string          `json:"moment"`
	Zone      string          `json:"zone"`
	DateStyle DateStyle       `json:"dateStyle,omitempty"`
	TimeStyle TimeStyle       `json:"timeStyle,omitempty"`
	Relative  *savedSpan      `json:"relative,omitempty"`
	Refresh   refresh         `json:"refresh,omitempty"`
	Options   *refreshOptions `json:"options,omitempty"`
}

// savedSpan is a relative time as the localizer keeps it, to write it in
// any language gomix speaks: how far, and whether words may stand for it.
type savedSpan struct {
	Unit    timeUnit `json:"unit"`
	Count   int64    `json:"count"`
	Numeric Numeric  `json:"numeric"`
}

// followLanguage attaches the localizer to a date without a locale, with
// what to write it again from, or puts the chosen refresh behaviour on a
// date with one.
func (date *RootComponent) followLanguage() {
	if date.locale != "" {
		dateLocalizer.Detach(date.element)
		date.refresh.attach(date)
		return
	}
	moment := date.localMoment()
	zone, _ := moment.Zone()
	saved := localization{
		Moment: moment.Format(time.RFC3339Nano), Zone: zone,
		DateStyle: date.dateStyle, TimeStyle: date.timeStyle, Refresh: date.refresh,
	}
	if date.relative {
		span := spanBetween(date.moment, date.relativeBase())
		saved.Relative = &savedSpan{Unit: span.unit, Count: span.count, Numeric: date.numeric}
	}
	// Until a page names its language, the date reads in English, and so
	// does a refresh.
	inEnglish := *date
	inEnglish.locale = English
	date.refresh.attach(&inEnglish)
	if date.refresh != refreshInReaderLocale {
		options := date.refreshOptions(refreshInLocale)
		saved.Options = &options
	}
	state, _ := json.Marshal(saved)
	dateLocalizer.Attach(date.element, string(state))
}

// localize writes the date target in language, in the closest language
// gomix speaks: its text, and a relative time's title. When Refresh was
// chosen, or gomix speaks no language close to language, the browser
// writes it again with Intl in language.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	moment, err := time.Parse(time.RFC3339Nano, saved.Moment)
	if err != nil {
		return
	}
	_, offset := moment.Zone()
	written := RootComponent{
		moment: moment.In(time.FixedZone(saved.Zone, offset)), locale: Locale(language),
		dateStyle: saved.DateStyle, timeStyle: saved.TimeStyle,
	}
	if text := target.GetNode().FirstChild; text != nil {
		text.Data = written.String()
		if saved.Relative != nil {
			span := relativeSpan{unit: saved.Relative.Unit, count: saved.Relative.Count}
			text.Data = writeRelative(span, saved.Relative.Numeric, written.locale)
		}
	}
	if saved.Relative != nil {
		target.Title(written.absolute(DateStyleFull, TimeStyleShort))
	}
	spoken := calendarOf(written.locale).language
	if saved.Options != nil && (saved.Refresh == refreshInLocale || spoken.Base() != language.Base()) {
		options := *saved.Options
		options.Locale = Locale(language)
		formatDateData.Attach(target, options)
	}
}
