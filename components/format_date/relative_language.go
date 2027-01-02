package formatdate

import "github.com/raitucarp/gomix/i18n"

// languageRelative is how a language writes relative times, by unit.
type languageRelative struct {
	language i18n.Language
	units    map[timeUnit]relativeUnit
}

// relativeLanguages are the languages of languageRelatives, in order, for
// matching.
var relativeLanguages = func() []i18n.Language {
	languages := make([]i18n.Language, len(languageRelatives))
	for index, entry := range languageRelatives {
		languages[index] = entry.language
	}
	return languages
}()

// relativeOf is how locale writes relative times: as the closest language
// gomix speaks, as the Unicode CLDR judges it, or as English when none is
// close. It also names the language matched, whose plural rules choose
// the forms.
func relativeOf(locale Locale) languageRelative {
	matched := i18n.Match(string(locale), relativeLanguages)
	for _, entry := range languageRelatives {
		if entry.language == matched {
			return entry
		}
	}
	return languageRelatives[0]
}
