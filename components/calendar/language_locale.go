package calendar

import "github.com/raitucarp/gomix/i18n"

// languageLocale is the locale of a language.
type languageLocale struct {
	language i18n.Language
	locale   Locale
}

// localeLanguages are the languages of languageLocales, in order, for
// matching.
var localeLanguages = func() []i18n.Language {
	languages := make([]i18n.Language, len(languageLocales))
	for index, entry := range languageLocales {
		languages[index] = entry.language
	}
	return languages
}()

// ForLanguage is the locale of language, or of the closest language gomix
// has a locale for, as the Unicode CLDR judges it: pt takes pt-BR's,
// en-AU en-GB's. It is English's when none is close. A calendar whose
// locale is not set takes the locale of the page's language this way.
func ForLanguage(language i18n.Language) Locale {
	matched := i18n.Match(string(language), localeLanguages)
	for _, entry := range languageLocales {
		if entry.language == matched {
			return entry.locale
		}
	}
	return English
}
