package formatdate

import "github.com/raitucarp/gomix/i18n"

// languageCalendar is how a language writes dates.
type languageCalendar struct {
	language i18n.Language
	calendar calendar
}

// calendarLanguages are the languages of languageCalendars, in order, for
// matching.
var calendarLanguages = func() []i18n.Language {
	languages := make([]i18n.Language, len(languageCalendars))
	for index, entry := range languageCalendars {
		languages[index] = entry.language
	}
	return languages
}()

// calendarOf is how locale writes dates: as the closest language gomix
// speaks, as the Unicode CLDR judges it, so de-CH writes as German and
// en-AU as British English, or as English when none is close. It also
// names the language matched.
func calendarOf(locale Locale) languageCalendar {
	matched := i18n.Match(string(locale), calendarLanguages)
	for _, entry := range languageCalendars {
		if entry.language == matched {
			return entry
		}
	}
	return languageCalendars[0]
}
