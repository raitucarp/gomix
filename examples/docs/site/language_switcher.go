package site

// siteLanguages are the languages the site speaks, English first: the
// address of a page in English has no language in it.
var siteLanguages = []Language{LanguageEnglish, LanguageIndonesian, LanguageSpanish, LanguageJapanese, LanguageChineseSimplified, LanguageArabic}

// untranslatedSections hold pages that translating the site's words would
// barely change, such as a list of icons or an API reference, so they are
// served in English alone. That keeps the static site within what GitHub
// Pages holds.
var untranslatedSections = []SiteSection{Icons, Reference}

// languageSwitcher offers the page in each language it is served in: a
// menu of links, each naming its language in that language. A page in one
// language has none. Each link names its language with hreflang, so the
// page leaves it pointing where it does, and the router loads the page
// whole, since every part of it changes.
func languageSwitcher(page *Page) IsComponent {
	spoken := page.SpokenLanguages()
	if len(spoken) < 2 {
		return Span()
	}
	items := make([]IsComponent, 0, len(spoken))
	for _, language := range spoken {
		code := LanguageCode(language)
		item := MenuItem(string(language), Span(Text(language.Name())).Element().Lang(code)).
			Href(page.AddressIn(language)).HrefLang(language)
		if language == page.Language() {
			item.Element().AriaCurrentPage()
		}
		items = append(items, item)
	}
	trigger := MenuTrigger(Icon(LuLanguages()).FromStylesheet(), Span(Text(page.Language().Name())).Element().Style(languageNameStyle...))
	trigger.Element().AriaLabelTranslation(SiteMessages.Language()).Style(languageTriggerStyle...)
	return Menu("site-languages", trigger, MenuContent(items...))
}

var (
	languageTriggerStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(1.5), H(9), Px(2.5), RoundedMd(), TextSm(), FontMedium(), TextColor(TokenInkSoft), BgTransparent(),
		Hover(BgColor(TokenSurfaceTint), TextColor(TokenInk)),
	}
	// The language's name shows from the medium breakpoint; below it the
	// icon alone stands for the menu.
	languageNameStyle = []ApplyProp{Hidden(), Md(Inline())}
)
