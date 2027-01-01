package cafe

// languagePage is what the switcher needs of a page: the languages the
// site speaks, the one it is said in, and its address in each.
type languagePage interface {
	Languages() []Language
	Language() Language
	AddressIn(Language) string
}

// LanguageSwitcher links to the page being shown in every language the
// site speaks, each named in itself: English, Indonesia, 日本語. Language
// marks each link with hreflang and lang, so a screen reader says its
// name in that language and the page keeps its address as written,
// instead of pointing it at the page's own language as it does its other
// links. The current language is marked as the current page.
func LanguageSwitcher(page languagePage) IsComponent {
	links := []IsComponent{VisuallyHidden(Heading(Translation(Messages.Languages())))}
	for _, language := range page.Languages() {
		link := Link(Text(language.Name())).Href(page.AddressIn(language)).Language(language)
		if language == page.Language() {
			link = link.Current()
		}
		links = append(links, link)
	}
	return Box(Stack(links...).DirectionRow().Gap(3).AlignCenter()).AsNavigation()
}
