package formatnumber

import "strings"

// Locale is a BCP 47 language tag, such as "en-US" or "de-CH". Any tag is
// accepted: the server formats tags it does not know in their language,
// or in English.
type Locale string

// The locales the server formats exactly.
const (
	English             Locale = "en-US"
	BritishEnglish      Locale = "en-GB"
	German              Locale = "de-DE"
	French              Locale = "fr-FR"
	Spanish             Locale = "es-ES"
	BrazilianPortuguese Locale = "pt-BR"
	Japanese            Locale = "ja-JP"
	Indonesian          Locale = "id-ID"
)

// knownLocales are the locales above, the first of each language standing
// for the whole language.
var knownLocales = []Locale{English, BritishEnglish, German, French, Spanish, BrazilianPortuguese, Japanese, Indonesian}

// Served is the locale the server formats locale in: the same tag, else
// the first locale declared here of its language, else English.
func (locale Locale) Served() Locale { return resolve(locale) }

// resolve returns the known locale that formats locale: the same tag,
// else the first known locale of its language, else English.
func resolve(locale Locale) Locale {
	tag := strings.ToLower(strings.ReplaceAll(string(locale), "_", "-"))
	for _, known := range knownLocales {
		if strings.ToLower(string(known)) == tag {
			return known
		}
	}
	language, _, _ := strings.Cut(tag, "-")
	for _, known := range knownLocales {
		if knownLanguage, _, _ := strings.Cut(strings.ToLower(string(known)), "-"); knownLanguage == language {
			return known
		}
	}
	return English
}
