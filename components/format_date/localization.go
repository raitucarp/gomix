package formatdate

import (
	"encoding/json"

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
// its text in each locale the server knows, or, when relative, how far it
// is and its title in each of those locales, and how the browser writes
// it in a language the server does not know.
type localization struct {
	Texts    map[Locale]string `json:"texts,omitempty"`
	Relative *savedSpan        `json:"relative,omitempty"`
	Titles   map[Locale]string `json:"titles,omitempty"`
	Refresh  refresh           `json:"refresh,omitempty"`
	Options  *refreshOptions   `json:"options,omitempty"`
}

// savedSpan is a relative time as the localizer keeps it, to write it in
// any language gomix speaks: how far, and whether words may stand for it.
type savedSpan struct {
	Unit    timeUnit `json:"unit"`
	Count   int64    `json:"count"`
	Numeric Numeric  `json:"numeric"`
}

// followLanguage attaches the localizer to a date without a locale, with
// its text in every locale the server knows, or the span of a relative
// time, or puts the chosen refresh behaviour on a date with one.
func (date *RootComponent) followLanguage() {
	if date.locale != "" {
		dateLocalizer.Detach(date.element)
		date.refresh.attach(date)
		return
	}
	saved := localization{Refresh: date.refresh}
	if date.relative {
		span := spanBetween(date.moment, date.relativeBase())
		saved.Relative = &savedSpan{Unit: span.unit, Count: span.count, Numeric: date.numeric}
		saved.Titles = map[Locale]string{}
	} else {
		saved.Texts = map[Locale]string{}
	}
	for _, known := range knownLocales {
		written := *date
		written.locale = known
		if date.relative {
			saved.Titles[known] = written.absolute(DateStyleFull, TimeStyleShort)
		} else {
			saved.Texts[known] = written.String()
		}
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

// localize writes the date target in language: a relative time in any
// language gomix speaks, else the text of the locale the server formats
// language in, with the title of that locale. When Refresh was chosen, or
// the server knows no locale of language, the browser writes it again
// with Intl in language, the title as well.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	served := resolve(Locale(language))
	if text := target.GetNode().FirstChild; text != nil {
		text.Data = saved.Texts[served]
		if saved.Relative != nil {
			span := relativeSpan{unit: saved.Relative.Unit, count: saved.Relative.Count}
			text.Data = writeRelative(span, saved.Relative.Numeric, Locale(language))
		}
	}
	if title, found := saved.Titles[served]; found {
		target.Title(title)
	}
	if saved.Options != nil && (saved.Refresh == refreshInLocale || i18n.Language(served).Base() != language.Base()) {
		options := *saved.Options
		options.Locale = Locale(language)
		formatDateData.Attach(target, options)
	}
}
