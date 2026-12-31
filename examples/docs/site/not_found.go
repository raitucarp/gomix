package site

// notFound is the page for an address the site does not have. It says so
// kindly, opens the site's search from a box that has the focus already,
// guesses from the address which pages the reader meant, and offers three
// ways back in. It fits on one screen, and nothing on it moves.
func notFound(*Page) IsComponent {
	pages := Pages()
	search := searchModal()
	current := DocumentationPage{SourceFile: "site/not_found.go"}
	menu := siteMenu(pages, current)
	return Div(
		skipLink(),
		searchingHeader(current, menu, search),
		Router(Div(menu, Main(
			Div(
				notFoundPicture(),
				Div(
					P(Text("404: page not found")).Element().Style(notFoundCodeStyle...),
					H1(Text("This page is off the map.")).Element().Style(notFoundTitleStyle...),
					P(Text("Nothing lives at this address. The link may be old, or the page moved when the site was rebuilt. Search for it, or take one of the paths below.")).
						Element().Style(notFoundLeadStyle...),
					notFoundSearch(search),
					notFoundGuesses(),
				).Element().Style(notFoundWordsStyle...),
			).Element().Style(notFoundTopStyle...),
			Nav(sectionLink(GettingStarted), sectionLink(Components), sectionLink(Reference)).
				Element().Aria("label", "Sections").Element().Style(notFoundSectionsStyle...),
		).Element().Style(notFoundStyle...).Id(mainContentId))).Outlet(pageOutlet),
		footer(pages),
	)
}

// notFoundPicture is the mascot, lost, with a map at a signpost: above the
// words on narrow screens, beside them on wide ones.
func notFoundPicture() IsComponent {
	tile, found := illustrationOf("/hero/not-found")
	if !found {
		return HtmlFragment()
	}
	return Div(illustration(tile)).Element().Style(notFoundPictureStyle...)
}

var (
	notFoundStyle         = []ApplyProp{CssFlex(), FlexCol(), Gap(8), MaxW(screenWidth), MxAuto(), Px(4), Pt(4), Pb(8), Md(Px(8), Pt(12), Pb(12), Gap(12))}
	notFoundTopStyle      = []ApplyProp{CssGrid(), ItemsCenter(), Gap(2), Lg(GridCols(2), Gap(12))}
	notFoundPictureStyle  = []ApplyProp{W(56), MaxWFull(), MxAuto(), Md(W(80)), Lg(WFull(), OrderLast())}
	notFoundWordsStyle    = []ApplyProp{CssFlex(), FlexCol(), ItemsStart(), Gap(4), MinW(0), Md(Gap(5))}
	notFoundCodeStyle     = []ApplyProp{M(0), FontMono(), TextSm(), FontSemibold(), TextColor(TokenPaletteInk)}
	notFoundTitleStyle    = []ApplyProp{M(0), Text3xl(), FontExtraBold(), TrackingTight(), TextBalance(), Md(Text5xl())}
	notFoundLeadStyle     = []ApplyProp{M(0), MaxW(140), TextColor(TokenInkSoft), TextPretty(), Md(TextLg())}
	notFoundSectionsStyle = []ApplyProp{CssGrid(), GridCols(3), Gap(3), Md(Gap(5))}
)
