package gomix

import (
	"slices"
	"strings"

	"github.com/raitucarp/gomix/i18n"
)

// PageLanguages are the languages, of those the site speaks, that a page is
// served in, as for a page no translation would change, such as a list of
// icons or an API reference. The site's default language is always one of
// them. Pages in other languages link to the page at its default address,
// and search engines and the sitemap hear only of the languages it has.
// Give it to PageAt; a page's children speak the same unless they name
// their own.
func PageLanguages(languages ...i18n.Language) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.spoken = languages
			}
		}
	}
}

// FragmentLanguages are the languages, of those the site speaks, that a
// fragment is served in, as for one no translation would change, such as a
// file's code. The site's default language is always one of them, and
// pages in other languages load the fragment from its default address.
// Give it to FragmentAt.
func FragmentLanguages(languages ...i18n.Language) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return FragmentScope, func(params ...any) {
			if fragment, ok := fragmentOf(params); ok {
				fragment.spoken = languages
			}
		}
	}
}

// SpokenLanguages are the languages the page is served in, the site's
// default first: those it names with PageLanguages that the site speaks,
// or else every language the site speaks.
func (page *Page) SpokenLanguages() []i18n.Language {
	return spokenLanguages(page.spoken, page.Languages())
}

// AddressIn is the page's address in a language: its own path under the
// language's tag, or as it is in the default language. A link to it is
// left as it is when the page is said in its own language if the link
// names the language with hreflang, as a language switcher's links do.
func (page *Page) AddressIn(language i18n.Language) string {
	languages := page.Languages()
	return languagePath(language, languages, withoutLanguage(page.requestPath(), languages))
}

// spokenLanguages keeps, in the site's order, the site's languages that a
// page names, and always the default; a page naming none speaks them all.
func spokenLanguages(named []i18n.Language, site []i18n.Language) []i18n.Language {
	if len(named) == 0 {
		return site
	}
	spoken := []i18n.Language{site[0]}
	for _, language := range site[1:] {
		if slices.Contains(named, language) {
			spoken = append(spoken, language)
		}
	}
	return spoken
}

// addressLanguages maps the path of each page that speaks only some of the
// site's languages to those languages, so a link in another language can
// point at the page's default address instead of one it does not have.
type addressLanguages map[string][]i18n.Language

// siteAddressLanguages indexes the pages and fragments that name their
// languages, at their own path and at each path a static build writes for
// them.
func siteAddressLanguages(pages []*Page, fragments []*Fragment, site []i18n.Language) addressLanguages {
	index := addressLanguages{}
	for _, page := range pages {
		index.add(page.spoken, site, string(page.path), page.staticGenerationPaths)
	}
	for _, fragment := range fragments {
		index.add(fragment.spoken, site, string(fragment.path), fragment.staticGenerationPaths)
	}
	return index
}

// add records the languages a page or fragment names at its path and at
// each path a static build writes for it.
func (index addressLanguages) add(named []i18n.Language, site []i18n.Language, path string, generated []string) {
	if len(named) == 0 {
		return
	}
	spoken := spokenLanguages(named, site)
	index[routeKey(path)] = spoken
	for _, route := range generated {
		index[routeKey(route)] = spoken
	}
}

// speaks reports whether the page at a path is served in the language;
// a path the index does not hold speaks every language.
func (index addressLanguages) speaks(route string, language i18n.Language) bool {
	spoken, named := index[routeKey(route)]
	return !named || slices.Contains(spoken, language)
}

// fragmentOf returns the fragment a fragment parameter is applied to.
func fragmentOf(params []any) (*Fragment, bool) {
	if len(params) == 0 {
		return nil, false
	}
	fragment, ok := params[0].(*Fragment)
	return fragment, ok
}

// routeKey is a path without its trailing slash, so /icons/ and /icons
// name the same page.
func routeKey(route string) string {
	if trimmed := strings.TrimSuffix(route, "/"); trimmed != "" {
		return trimmed
	}
	return "/"
}
