package i18n

import bcp47 "golang.org/x/text/language"

// Match picks, from the languages an app speaks, the one closest to what a
// reader asks for in an Accept-Language header, as the Unicode CLDR judges
// it: pt asks for pt-BR, zh-TW for zh-Hant and the old tag in for id. With
// no close match it is the first language the app speaks.
func Match(acceptLanguage string, spoken []Language) Language {
	if len(spoken) == 0 {
		return ""
	}
	tags := make([]bcp47.Tag, len(spoken))
	for index, language := range spoken {
		tags[index] = language.tag()
	}
	_, index := bcp47.MatchStrings(bcp47.NewMatcher(tags), acceptLanguage)
	return spoken[index]
}
