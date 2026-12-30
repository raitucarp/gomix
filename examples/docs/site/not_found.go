package site

// notFound is the page for an address the site does not have.
func notFound(*Page) IsComponent {
	var cards []IsComponent
	for _, section := range sections {
		cards = append(cards, galleryCard(section.Title, section.Summary, section.Path, sectionIcon(section), sectionBlend(section)))
	}
	return Div(
		header(Pages(), DocumentationPage{SourceFile: "site/not_found.go"}),
		Main(
			Motion(Div(
				P(Text("404")).Element().Style(notFoundCodeStyle...),
				Motion(H1(Text("This page wandered off."))).TextShimmer().Element().Style(notFoundTitleStyle...),
				P(Text("There is no page at this address. It may have moved when the site was rebuilt; one of these sections will get you back on track.")).Element().Style(notFoundLeadStyle...),
				Button(Icon(LuArrowLeft()), Text("Back to the home page")).AsLink("/").VariantSolid(),
			).Element().Style(notFoundHeroStyle...)).BackdropAurora(),
			Div(gallery(cards...)).Element().Style(notFoundGalleryStyle...),
		).Element().Id(mainContentId),
		footer(Pages()),
	)
}

var (
	notFoundHeroStyle    = []ApplyProp{CssFlex(), FlexCol(), ItemsCenter(), TextCenter(), Gap(4), Px(6), Py(24)}
	notFoundCodeStyle    = []ApplyProp{FontMono(), TextSm(), FontSemibold(), TextColor(TokenPaletteInk), TrackingWidest()}
	notFoundTitleStyle   = []ApplyProp{Text4xl(), FontExtraBold(), TrackingTight(), Md(Text6xl())}
	notFoundLeadStyle    = []ApplyProp{MaxW(140), TextLg(), TextColor(TokenInkSoft)}
	notFoundGalleryStyle = []ApplyProp{MaxW(screenWidth), MxAuto(), Px(4), Pb(16), Md(Px(8))}
)
