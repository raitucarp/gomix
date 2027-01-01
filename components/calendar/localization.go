package calendar

import (
	"encoding/json"
	"time"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// calendarLocalizer renders a calendar whose locale is not set again in
// the language of the page, with that language's month and weekday names
// and first day of the week.
const calendarLocalizer element.Localizer = "calendar"

func init() {
	element.RegisterLocalizer(calendarLocalizer, localize)
}

// localization is what a calendar is rendered again from: its options,
// without the locale.
type localization struct {
	Name             string         `json:"name"`
	Month            string         `json:"month"`
	Today            string         `json:"today"`
	Value            []string       `json:"value,omitempty"`
	Range            bool           `json:"range,omitempty"`
	Min              string         `json:"min,omitempty"`
	Max              string         `json:"max,omitempty"`
	DisabledDates    []string       `json:"disabledDates,omitempty"`
	DisabledWeekdays []time.Weekday `json:"disabledWeekdays,omitempty"`
	FirstDayOfWeek   *time.Weekday  `json:"firstDayOfWeek,omitempty"`
	Unsubmitted      bool           `json:"unsubmitted,omitempty"`
}

// shownLocale is the locale the calendar renders in: the one chosen, else
// that of the language it is rendered in, with the first day of the week
// chosen, if any.
func (calendar *RootComponent) shownLocale() Locale {
	locale := calendar.locale
	if !calendar.localeChosen {
		locale = English
		if calendar.language != "" {
			locale = ForLanguage(calendar.language)
		}
	}
	if calendar.firstDayChosen {
		locale.FirstDayOfWeek = calendar.firstDayOfWeek
	}
	return locale
}

// followLanguage attaches the localizer to a calendar whose locale is not
// set, with what to render it from, or takes it away once a locale is
// chosen or the page's language is known.
func (calendar *RootComponent) followLanguage() {
	if calendar.localeChosen || calendar.language != "" {
		calendarLocalizer.Detach(calendar.element)
		return
	}
	saved := localization{
		Name:             calendar.name,
		Month:            calendar.month.Format(monthLayout),
		Today:            iso(calendar.today),
		Range:            calendar.options.Range,
		Min:              calendar.options.Min,
		Max:              calendar.options.Max,
		DisabledDates:    calendar.options.DisabledDates,
		DisabledWeekdays: calendar.options.DisabledWeekdays,
		Unsubmitted:      calendar.unsubmitted,
	}
	for _, chosen := range calendar.value {
		saved.Value = append(saved.Value, iso(chosen))
	}
	if calendar.firstDayChosen {
		saved.FirstDayOfWeek = &calendar.firstDayOfWeek
	}
	state, _ := json.Marshal(saved)
	calendarLocalizer.Attach(calendar.element, string(state))
}

// localize renders the calendar target in language: it builds the
// calendar again from state, in that language, and puts its parts under
// target, whose own attributes, such as its size, stay.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	calendar := Root(saved.Name)
	calendar.language = language
	calendar.month, _ = time.Parse(monthLayout, saved.Month)
	calendar.today, _ = time.Parse(isoLayout, saved.Today)
	for _, text := range saved.Value {
		if chosen, err := time.Parse(isoLayout, text); err == nil {
			calendar.value = append(calendar.value, chosen)
		}
	}
	calendar.options.Range = saved.Range
	calendar.options.Min = saved.Min
	calendar.options.Max = saved.Max
	calendar.options.DisabledDates = saved.DisabledDates
	calendar.options.DisabledWeekdays = saved.DisabledWeekdays
	if saved.FirstDayOfWeek != nil {
		calendar.firstDayOfWeek = *saved.FirstDayOfWeek
		calendar.firstDayChosen = true
	}
	if saved.Unsubmitted {
		calendar.Unsubmitted()
	}
	removeChildren(target)
	built := calendar.element.GetNode()
	for built.FirstChild != nil {
		part := built.FirstChild
		built.RemoveChild(part)
		target.GetNode().AppendChild(part)
	}
	calendar.element = target
	calendar.update()
}
