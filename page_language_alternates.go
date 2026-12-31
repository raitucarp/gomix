package gomix

import "github.com/raitucarp/gomix/element"

// defaultAlternate is the hreflang value of the version for readers whose
// language the site does not speak.
const defaultAlternate element.LanguageCode = "x-default"

// languageAlternates point search engines at the page in each language
// the site speaks, and at the default language for anyone else, when the
// site speaks more than one.
func (page *Page) languageAlternates() []element.IsHeadElement {
	languages := page.Languages()
	if len(languages) < 2 {
		return nil
	}
	path := withoutLanguage(page.requestPath(), languages)
	var head []element.IsHeadElement
	for _, language := range languages {
		address := absoluteAddress(page.siteAddress, publishedPath(languagePath(language, languages, path)))
		head = append(head, element.Link().Rel(element.RelAlternate).HrefLang(element.LanguageCode(language)).Href(address))
	}
	defaultAddress := absoluteAddress(page.siteAddress, publishedPath(path))
	return append(head, element.Link().Rel(element.RelAlternate).HrefLang(defaultAlternate).Href(defaultAddress))
}
