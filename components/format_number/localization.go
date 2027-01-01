package formatnumber

import (
	"encoding/json"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// numberLocalizer writes a number without a locale again for the language
// of the page.
const numberLocalizer element.Localizer = "format-number"

func init() {
	element.RegisterLocalizer(numberLocalizer, localize)
}

// localization is what a number without a locale is written again from:
// its text in each locale the server knows, and how the browser writes it
// in a language the server does not know.
type localization struct {
	Texts   map[Locale]string `json:"texts"`
	Refresh refresh           `json:"refresh,omitempty"`
	Format  options           `json:"format"`
}

// followLanguage attaches the localizer to a number without a locale, with
// its text in every locale the server knows, or puts the chosen refresh
// behaviour on a number with one.
func (number *RootComponent) followLanguage() {
	if number.locale != "" {
		numberLocalizer.Detach(number.element)
		number.refresh.attach(number.element, number.locale, number.options)
		return
	}
	// Until a page names its language, the number reads in English, and
	// so does a refresh.
	number.refresh.attach(number.element, English, number.options)
	saved := localization{Texts: map[Locale]string{}, Refresh: number.refresh, Format: number.options}
	for _, known := range knownLocales {
		saved.Texts[known] = format(number.value, known, number.options)
	}
	state, _ := json.Marshal(saved)
	numberLocalizer.Attach(number.element, string(state))
}

// localize writes the number target in language: the text of the locale
// the server formats language in. When Refresh was chosen, or the server
// knows no locale of language, the browser writes it again with
// Intl.NumberFormat in language.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	served := resolve(Locale(language))
	if text := target.GetNode().FirstChild; text != nil {
		text.Data = saved.Texts[served]
	}
	if saved.Refresh == refreshInLocale || (saved.Refresh == noRefresh && i18n.Language(served).Base() != language.Base()) {
		refreshInLocale.attach(target, Locale(language), saved.Format)
	}
}
