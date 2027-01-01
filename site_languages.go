package gomix

import (
	"strings"

	"github.com/raitucarp/gomix/i18n"
)

// SiteLanguages are the languages the site speaks, the first its default.
// Every page and fragment is served in the default language at its own
// path and in each other language under the language's tag, /guides/ and
// /id/guides/, and a static build writes them all. Each page says its
// phrases in its language, sets lang and dir on <html>, points its links
// at pages in the same language, and tells search engines where its other
// languages are. With no languages a site speaks English.
func SiteLanguages(languages ...i18n.Language) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.languages = languages
		}
	}
}

// defaultLanguages is what a site speaks when it names no languages.
var defaultLanguages = []i18n.Language{i18n.English}

// siteLanguages are the languages the app speaks, its default first.
func (app *Application) siteLanguages() []i18n.Language {
	if len(app.web.languages) == 0 {
		return defaultLanguages
	}
	return app.web.languages
}

// languageOf is the language of a request's path: the language whose tag
// starts it, or the default.
func languageOf(path string, languages []i18n.Language) i18n.Language {
	if len(languages) == 0 {
		languages = defaultLanguages
	}
	for _, language := range languages[1:] {
		if prefix := "/" + string(language); path == prefix || strings.HasPrefix(path, prefix+"/") {
			return language
		}
	}
	return languages[0]
}

// languagePath is where a path is served in a language: as it is in the
// default language, and under the language's tag in any other.
func languagePath(language i18n.Language, languages []i18n.Language, path string) string {
	if len(languages) == 0 || language == languages[0] {
		return path
	}
	return "/" + string(language) + path
}

// withoutLanguage takes the language's tag off the front of a path.
func withoutLanguage(path string, languages []i18n.Language) string {
	language := languageOf(path, languages)
	if len(languages) == 0 || language == languages[0] {
		return path
	}
	trimmed := strings.TrimPrefix(path, "/"+string(language))
	if trimmed == "" {
		return "/"
	}
	return trimmed
}

// Language is the language the page is said in, from its path.
func (page *Page) Language() i18n.Language {
	if page.language == "" {
		return page.Languages()[0]
	}
	return page.language
}

// Languages are the languages the site speaks, its default first.
func (page *Page) Languages() []i18n.Language {
	if len(page.languages) == 0 {
		return defaultLanguages
	}
	return page.languages
}

// Language is the language the fragment is said in, from its path.
func (fragment *Fragment) Language() i18n.Language {
	if fragment.language == "" {
		return languageOf("", fragment.languages)
	}
	return fragment.language
}

// pageAddresses is each of a page's paths in every language it speaks: as
// it is, then under each other language's tag.
func (app *Application) pageAddresses(page *Page, paths []string) []string {
	languages := app.siteLanguages()
	spoken := spokenLanguages(page.spoken, languages)
	all := make([]string, 0, len(paths)*len(spoken))
	for _, language := range spoken {
		for _, path := range paths {
			all = append(all, languagePath(language, languages, path))
		}
	}
	return all
}

// everyLanguage is each path in every language the site speaks: as it is,
// then under each other language's tag.
func (app *Application) everyLanguage(paths []string) []string {
	languages := app.siteLanguages()
	all := make([]string, 0, len(paths)*len(languages))
	for _, language := range languages {
		for _, path := range paths {
			all = append(all, languagePath(language, languages, path))
		}
	}
	return all
}
