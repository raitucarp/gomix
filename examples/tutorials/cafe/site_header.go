package cafe

// The site's pages, written as English paths. On a page in another
// language gomix points them at that language: /menu/ becomes /id/menu/
// on an Indonesian page.
const (
	homePath = "/"
	menuPath = "/menu/"
)

// siteHeader is the café's name and tagline, links to its pages and the
// language switcher. here is the path of the page being shown.
func siteHeader(page languagePage, here string) IsComponent {
	return Box(
		Stack(
			Stack(
				Stack(Icon(LuCoffee()), Heading(Text("Warung Pagi")).SizeLarge()).DirectionRow().Gap(2).AlignCenter(),
				StyledText(Translation(Messages.Tagline())).ToneMuted(),
			).Gap(1),
			Stack(
				Box(
					Stack(
						pageLink(Messages.Home(), homePath, here),
						pageLink(Messages.Menu(), menuPath, here),
					).DirectionRow().Gap(4),
				).AsNavigation(),
				LanguageSwitcher(page),
			).DirectionRow().JustifyBetween().AlignCenter().Component().FlexWrap().Gap(4),
		).Gap(4),
	).AsHeader()
}

// pageLink links to one of the site's pages, marked when it is the page
// being shown.
func pageLink(name LanguagePhrase, path string, here string) IsComponent {
	link := Link(Translation(name)).Href(path).VariantUnderlined()
	if path == here {
		link = link.Current()
	}
	return link
}
