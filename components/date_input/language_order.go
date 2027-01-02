package dateinput

import "github.com/raitucarp/gomix/i18n"

// languageOrder is how a language writes a date in numbers.
type languageOrder struct {
	language  i18n.Language
	order     Order
	separator string
	// ending is the text after the last number, such as the period that
	// ends a Hungarian or Korean date: 2026. 03. 05.
	ending string
}

// orderLanguages are the languages of languageOrders, in order, for
// matching.
var orderLanguages = func() []i18n.Language {
	languages := make([]i18n.Language, len(languageOrders))
	for index, entry := range languageOrders {
		languages[index] = entry.language
	}
	return languages
}()

// orderOf is how language writes a date in numbers, or the closest
// language gomix knows, as the Unicode CLDR judges it; English's when
// none is close.
func orderOf(language i18n.Language) languageOrder {
	matched := i18n.Match(string(language), orderLanguages)
	for _, entry := range languageOrders {
		if entry.language == matched {
			return entry
		}
	}
	return languageOrders[0]
}
