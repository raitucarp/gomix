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
// its text, and its title when relative, in each locale the server
// knows, and how the browser writes it in a language the server does not
// know.
type localization struct {
	Texts   map[Locale]string `json:"texts"`
	Titles  map[Locale]string `json:"titles,omitempty"`
	Refresh refresh           `json:"refresh,omitempty"`
	Options *refreshOptions   `json:"options,omitempty"`
}

// followLanguage attaches the localizer to a date without a locale, with
// its text in every locale the server knows, or puts the chosen refresh
// behaviour on a date with one.
func (date *RootComponent) followLanguage() {
	if date.locale != "" {
		dateLocalizer.Detach(date.element)
		date.refresh.attach(date)
		return
	}
	saved := localization{Texts: map[Locale]string{}, Refresh: date.refresh}
	for _, known := range knownLocales {
		written := *date
		written.locale = known
		saved.Texts[known] = written.String()
		if date.relative {
			if saved.Titles == nil {
				saved.Titles = map[Locale]string{}
			}
			saved.Titles[known] = written.absolute(DateStyleFull, TimeStyleShort)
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

// localize writes the date target in language: the text of the locale the
// server formats language in. When Refresh was chosen, or the server
// knows no locale of language, the browser writes it again with Intl in
// language.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	served := resolve(Locale(language))
	if text := target.GetNode().FirstChild; text != nil {
		text.Data = saved.Texts[served]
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
