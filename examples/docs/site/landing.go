package site

import "strconv"

// landing is the home page: what gomix is, the code that proves it beside
// what that code renders, and where to go next. Nothing on it waits for a
// scroll to appear, and nothing moves on its own.
func landing(page *Page) IsComponent {
	pages := Pages()
	current := DocumentationPage{SourceFile: "site/landing.go"}
	menu := siteMenu(pages, current)
	return Div(
		skipLink(),
		header(page, current, menu),
		Router(Div(
			menu,
			Main(
				landingHero(),
				landingProofs(),
				landingStarts(),
			).Element().Id(mainContentId),
		)).Outlet(pageOutlet),
		footer(pages),
	)
}

// landingHero is the top of the home page: the promise and the way in on
// one side, a component and what it renders on the other. The component
// and its card are laid out left to right on every page and the card is
// written in English, while the code window's copy button speaks the
// page's language.
func landingHero() IsComponent {
	return Section(
		Div(
			Div(
				Badge(Icon(LuSparkles()).SizeSm(), Translation(SiteMessages.EarlyDevelopment())).VariantSurface(),
				H1(
					Translation(SiteMessages.HeroBefore()),
					Motion(Span(Translation(SiteMessages.HeroHighlight()))).TextGradient(),
					Translation(SiteMessages.HeroAfter()),
				).Element().Style(heroTitleStyle...),
				P(Translation(SiteMessages.HeroLead(catalogueSize()))).
					Element().Style(heroLeadStyle...),
				Div(
					Button(Translation(SiteMessages.GetStarted()), forward(LuArrowRight())).AsLink(string(GettingStarted.Path)).VariantSolid().SizeLg(),
					Button(Icon(LuBlocks()), Translation(SiteMessages.BrowseComponents())).AsLink(string(Components.Path)).VariantOutline().SizeLg(),
				).Element().Style(heroActionsStyle...),
				installCommand(),
			).Element().Style(heroWordsStyle...),
			Div(
				codeWindow("bread.go", landingCard, HighlightLanguageGo).Style(Mb(0)),
				Div(showcaseCard()).Element().InLanguage(LanguageEnglish).Style(heroResultStyle...),
			).Element().DirLtr().Style(heroProofStyle...),
		).Element().Style(heroInnerStyle...),
	).Element().Style(heroStyle...)
}

// installCommand shows the command that adds gomix to a module, with a
// button that copies it.
func installCommand() IsComponent {
	return Div(
		Span(Text("$")).Element().Style(installPromptStyle...),
		Code(Text(landingInstall)).Element().Style(installCodeStyle...),
		Clipboard(landingInstall, ClipboardTrigger()).SizeSm(),
	).Element().DirLtr().Style(installStyle...)
}

// showcaseCard is what landingCard renders.
func showcaseCard() *CardRootComponent {
	return Card(
		CardHeader(
			CardTitle(Text("Sourdough")),
			CardDescription(Text("Baked at six, gone by noon.")),
		),
		CardFooter(
			Button(Text("Reserve a loaf")).VariantSolid(),
		),
	).VariantElevated()
}

// landingProofs backs the hero's promise up: each proof is a claim, the
// code behind it and what that code does. The proofs are laid out left
// to right on every page; their words are English, and the copy buttons
// of their code windows speak the page's language.
func landingProofs() IsComponent {
	return Section(
		landingProof(
			"Typos stop at the compiler.",
			"Every element, attribute and component is a typed Go value. Your editor completes it, and a misspelt method never reaches the browser.",
			codeWindow("bread.go", landingTypo, HighlightLanguageGo).Style(Mb(0)),
			codeWindow(fileNames[HighlightLanguageShell], landingTypoBuild, HighlightLanguageShell).Style(Mb(0)),
		),
		landingProof(
			"Dark mode on every page, or on any part of one.",
			"Pages follow the reader's colour scheme, or the toggle at the top. A theme scope pins a scheme or a palette to part of a page, like the two cards here.",
			codeWindow("schemes.go", landingSchemes, HighlightLanguageGo).Style(Mb(0)),
			landingResult(SimpleGrid(
				ThemeScope(showcaseCard()).
					ColorSchemeLight().PaletteCyan().Transparent(),
				ThemeScope(showcaseCard()).
					ColorSchemeDark().PaletteCyan().Transparent(),
			).MinChildWidth(Rem(14)).Gap(4)),
		),
		landingProof(
			strconv.Itoa(catalogueSize())+" components, ready to use.",
			"Accessible controls, styled by recipes you can read and extend. The ones here work: try them.",
			codeWindow("order.go", landingOrder, HighlightLanguageGo).Style(Mb(0)),
			landingResult(landingOrderForm()),
		),
	).Element().DirLtr().Style(proofsStyle...)
}

// landingOrderForm is what landingOrder renders.
func landingOrderForm() IsComponent {
	return Stack(
		SegmentedControl(
			SegmentedControlItem("half", Text("Half")),
			SegmentedControlItem("whole", Text("Whole")),
		).Name("size").Label("Size").DefaultValue("whole"),
		Slider().Name("loaves").Label("Loaves").
			Minimum(1).Maximum(6).DefaultValue(2).ShowValue(),
		Switch(Text("Slice it for me")).Name("sliced"),
		Rating().Name("score").Label("Yesterday's loaf").
			DefaultValue(4),
	).Gap(6)
}

// landingProof is one proof: its claim and a line under it, then the code
// beside what it does.
func landingProof(claim string, lead string, code IsComponent, outcome IsComponent) IsComponent {
	return Div(
		H2(Text(claim)).Element().InLanguage(LanguageEnglish).Style(proofTitleStyle...),
		P(Text(lead)).Element().InLanguage(LanguageEnglish).Style(proofLeadStyle...),
		Div(code, outcome).Element().Style(proofPairStyle...),
	).Element().Style(proofStyle...)
}

// landingResult frames what a proof's code renders, the way a browser
// would, in English, as the code writes it.
func landingResult(content IsComponent) IsComponent {
	return Div(
		P(Text("localhost:3000")).Element().Style(resultBarStyle...),
		Div(content).Element().Style(resultBodyStyle...),
	).Element().InLanguage(LanguageEnglish).Style(resultStyle...)
}

// landingStarts are the three ways in: learn, browse or look something up.
func landingStarts() IsComponent {
	return Section(
		H2(Translation(SiteMessages.WhereToStart())).Element().Style(proofTitleStyle...),
		P(Text("Build a first page, browse what is ready to use, or look up any function. The menu at the top has the rest.")).Element().InLanguage(LanguageEnglish).Style(proofLeadStyle...),
		Div(sectionCard(GettingStarted), sectionCard(Components), sectionCard(Reference)).Element().Style(startsStyle...),
	).Element().Style(startsSectionStyle...)
}

// sectionCard is the gallery card of a section.
func sectionCard(section SiteSection) IsComponent {
	return GalleryCard(section.Title, section.Summary, section.Path, sectionIcon(section), sectionBlend(section))
}

var (
	heroStyle        = []ApplyProp{OverflowHidden()}
	heroInnerStyle   = []ApplyProp{CssGrid(), ItemsCenter(), Gap(12), MaxW(screenWidth), MxAuto(), Px(4), Pt(12), Pb(16), Md(Px(8)), Lg(GridCols(2), Gap(16), Pt(20), Pb(24))}
	heroWordsStyle   = []ApplyProp{CssFlex(), FlexCol(), ItemsStart(), Gap(6), MinW(0)}
	heroTitleStyle   = []ApplyProp{M(0), Text5xl(), FontExtraBold(), TrackingTight(), LeadingNone(), TextBalance(), Md(Text6xl())}
	heroLeadStyle    = []ApplyProp{M(0), MaxW(140), TextLg(), TextColor(TokenInkSoft), Leading(8), TextPretty()}
	heroActionsStyle = []ApplyProp{CssFlex(), FlexWrap(), Gap(3)}
	heroProofStyle   = []ApplyProp{Relative(), MinW(0), Sm(Pb(24))}
	heroResultStyle  = []ApplyProp{W(72), MaxWFull(), Mt(4), MlAuto(), Sm(Absolute(), Bottom(0), Right(0), Mt(0))}

	installStyle       = []ApplyProp{CssFlex(), ItemsCenter(), Gap(3), MaxWFull(), Pl(4), Pr(2), Py(2), RoundedFull(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurface), FontMono(), TextXs(), ShadowSm(), Sm(TextSm())}
	installPromptStyle = []ApplyProp{TextColor(TokenPaletteInk), SelectNone()}
	installCodeStyle   = []ApplyProp{MinW(0), BgTransparent(), TextColor(TokenInk), TextXs(), WhitespaceNowrap(), Truncate(), Sm(TextSm())}

	proofsStyle     = []ApplyProp{CssFlex(), FlexCol(), Gap(20), MaxW(screenWidth), MxAuto(), Px(4), Py(16), BorderT(), BorderColor(TokenEdgeFaint), Md(Px(8), Py(20), Gap(24))}
	proofStyle      = []ApplyProp{MinW(0)}
	proofTitleStyle = []ApplyProp{M(0), Text2xl(), FontBold(), TrackingTight(), TextBalance(), Md(Text3xl())}
	proofLeadStyle  = []ApplyProp{MaxW(160), Mt(3), Mb(8), TextLg(), TextColor(TokenInkSoft), TextPretty()}
	proofPairStyle  = []ApplyProp{CssGrid(), Gap(6), ItemsStart(), Lg(GridCols(2))}

	resultStyle     = []ApplyProp{CssFlex(), FlexCol(), MinW(0), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurface), OverflowHidden()}
	resultBarStyle  = []ApplyProp{M(0), Px(4), Py(2), TextXs(), FontMono(), TextColor(TokenInkFaint), BorderB(), BorderColor(TokenEdgeFaint)}
	resultBodyStyle = []ApplyProp{Px(6), Py(8)}

	startsSectionStyle = []ApplyProp{MaxW(screenWidth), MxAuto(), Px(4), Pt(16), Pb(16), BorderT(), BorderColor(TokenEdgeFaint), Md(Px(8), Pt(20), Pb(20))}
	startsStyle        = []ApplyProp{CssGrid(), Gap(5), Md(GridCols(3))}
)
