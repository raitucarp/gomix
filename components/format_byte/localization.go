package formatbyte

import (
	"encoding/json"

	formatnumber "github.com/raitucarp/gomix/components/format_number"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// sizeLocalizer writes a size without a locale again for the language of
// the page.
const sizeLocalizer element.Localizer = "format-byte"

func init() {
	element.RegisterLocalizer(sizeLocalizer, localize)
}

// knownLocales are the locales the server formats exactly.
var knownLocales = []Locale{English, BritishEnglish, German, French, Spanish, BrazilianPortuguese, Japanese, Indonesian}

// localization is what a size without a locale is written again from:
// its text in each locale the server knows, and how the browser writes it
// in a language the server does not know.
type localization struct {
	Texts   map[Locale]string `json:"texts"`
	Refresh refresh           `json:"refresh,omitempty"`
	Options refreshOptions    `json:"options"`
}

// followLanguage attaches the localizer to a size without a locale, with
// its text in every locale the server knows, or puts the chosen refresh
// behaviour on a size with one.
func (size *RootComponent) followLanguage(written writtenSize) {
	if size.locale != "" {
		sizeLocalizer.Detach(size.element)
		size.refresh.attach(size.element, size.locale, written)
		return
	}
	// Until a page names its language, the size reads in English, and so
	// does a refresh.
	size.refresh.attach(size.element, English, written)
	saved := localization{Texts: map[Locale]string{}, Refresh: size.refresh, Options: refreshOptionsOf(written)}
	for _, known := range knownLocales {
		inLocale := *size
		inLocale.locale = known
		saved.Texts[known] = inLocale.written().text()
	}
	state, _ := json.Marshal(saved)
	sizeLocalizer.Attach(size.element, string(state))
}

// localize writes the size target in language: the text of the locale the
// server formats language in. When Refresh was chosen, or the server
// knows no locale of language, the browser writes it again with
// Intl.NumberFormat in language.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	served := formatnumber.Locale(language).Served()
	if text := target.GetNode().FirstChild; text != nil {
		text.Data = saved.Texts[Locale(served)]
	}
	if saved.Refresh == refreshInLocale || (saved.Refresh == noRefresh && i18n.Language(served).Base() != language.Base()) {
		options := saved.Options
		options.Locale = formatnumber.Locale(language)
		formatByteData.Attach(target, options)
	}
}
