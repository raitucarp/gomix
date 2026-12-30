package site

import "strconv"

// landing is the home page: what gomix is, what it looks like, and the
// way into each part of the site.
func landing(*Page) IsComponent {
	pages := Pages()
	return Div(
		skipLink(),
		header(pages, DocumentationPage{SourceFile: "site/landing.go"}),
		Main(
			landingHero(),
			landingNumbers(),
			landingShowcase(),
			landingFeatures(),
			landingSections(),
			landingInvitation(),
		).Element().Id(mainContentId),
		footer(pages),
	)
}

// landingHero is the top of the home page.
func landingHero() IsComponent {
	return Motion(Section(
		Div(
			Motion(Badge(Icon(LuSparkles()).SizeSm(), Text("Early development: APIs still change")).VariantSurface()).EntranceFade(),
			Motion(H1(
				Text("Build the web in "),
				Motion(Span(Text("pure Go"))).TextShimmer(),
				Text("."),
			)).EntranceRise().Delay(80).Element().Style(heroTitleStyle...),
			Motion(P(Text("Typed HTML, utility styles, themes with dark mode and more than a hundred components, rendered on the server or generated as a static site. No templates, no JavaScript build step."))).
				EntranceRise().Delay(160).Element().Style(heroLeadStyle...),
			Motion(Div(
				Button(Text("Get started"), Icon(LuArrowRight())).AsLink(string(GettingStarted.Path)).VariantSolid().SizeLg(),
				Button(Icon(LuBlocks()), Text("Browse components")).AsLink(string(Components.Path)).VariantOutline().SizeLg(),
			)).EntranceRise().Delay(240).Element().Style(heroActionsStyle...),
			Motion(installCommand()).EntranceRise().Delay(320),
		).Element().Style(heroInnerStyle...),
	).Element().Style(heroStyle...)).BackdropAurora()
}

// installCommand shows the command that adds gomix to a module, with a
// button that copies it.
func installCommand() IsComponent {
	return Div(
		Span(Text("$")).Element().Style(installPromptStyle...),
		Code(Text(landingInstall)).Element().Style(installCodeStyle...),
		Clipboard(landingInstall, ClipboardTrigger()).SizeSm(),
	).Element().Style(installStyle...)
}

// landingNumbers sums gomix up in a few figures.
func landingNumbers() IsComponent {
	figures := []struct{ value, label string }{
		{strconv.Itoa(catalogueSize()), "components"},
		{"39", "icon sets"},
		{"1,899", "Google Fonts"},
		{"0", "JavaScript build steps"},
	}
	row := Div().Element().Style(numbersStyle...)
	for _, figure := range figures {
		row.Children(Div(
			Motion(P(Text(figure.value))).TextGradient().Element().Style(numberValueStyle...),
			P(Text(figure.label)).Element().Style(numberLabelStyle...),
		).Element().Style(numberStyle...))
	}
	return Motion(row).EntrancePop().Stagger(90)
}

// landingShowcase sets a whole app beside what it renders.
func landingShowcase() IsComponent {
	return landingBand(
		"Write Go. Get a page.",
		"This is a complete app. Every element, style and component is a typed Go value, so your editor completes it and the compiler checks it.",
		Div(
			Motion(Div(
				P(Text("main.go")).Element().Style(windowTitleStyle...),
				codeListing(landingApp, HighlightLanguageGo),
			).Element().Style(windowStyle...)).EntranceSlideFromStart(),
			Motion(Div(
				P(Text("localhost:3000")).Element().Style(windowTitleStyle...),
				Div(showcaseCard()).Element().Style(showcasePreviewStyle...),
			).Element().Style(windowStyle...)).EntranceSlideFromEnd().Delay(120),
		).Element().Style(showcaseStyle...),
	)
}

// showcaseCard is what the showcase app renders.
func showcaseCard() IsComponent {
	return Card(
		CardHeader(
			CardTitle(Text("Sourdough")),
			CardDescription(Text("Baked at six, gone by noon.")),
		),
		CardFooter(Button(Text("Reserve a loaf")).VariantSolid()),
	).VariantElevated()
}

// landingFeatures lists what gomix gives an app.
func landingFeatures() IsComponent {
	features := []struct {
		icon    IsComponent
		title   string
		summary string
	}{
		{LuCode(), "Typed HTML", "Every HTML element and attribute is a Go builder. Markup mistakes are compile errors, not surprises in the browser."},
		{LuPalette(), "Utility styles", "Tailwind's utility names as Go functions. Each page gets scoped CSS holding only the rules it uses."},
		{LuSunMoon(), "Themes and dark mode", "Radix colours, semantic tokens and palettes. Dark mode follows the reader, or a toggle, everywhere at once."},
		{LuBlocks(), "Components", "More than a hundred accessible components, styled by recipes you can read and extend."},
		{LuServer(), "Server or static", "Render each page on request, or generate a static site from the same code with one parameter."},
		{LuPuzzle(), "Addons", "htmx, Alpine.js, hyperscript, syntax highlighting, motion and Google Fonts, all driven from Go."},
	}
	var cards []IsComponent
	for _, feature := range features {
		cards = append(cards, Motion(Card(
			cardText(
				Motion(Span(Icon(feature.icon))).Blend(MotionBlendGo).Element().Style(featureIconStyle...),
				CardTitle(Text(feature.title)),
				CardDescription(Text(feature.summary)),
			),
		).VariantSubtle()).HoverGlow())
	}
	return landingBand(
		"Everything a web app needs, in one language.",
		"gomix covers the whole page, from the markup to the motion, without leaving Go.",
		Motion(SimpleGrid(cards...).MinChildWidth(Rem(17)).Gap(5)).EntranceRise().Stagger(70),
	)
}

// landingSections is a gallery of the site's sections.
func landingSections() IsComponent {
	var cards []IsComponent
	for _, section := range sections {
		cards = append(cards, galleryCard(section.Title, section.Summary, section.Path, sectionIcon(section), sectionBlend(section)))
	}
	return landingBand(
		"Find your way around.",
		"Start with the basics, go deep with a guide, build a whole app in a tutorial, or look anything up.",
		Motion(gallery(cards...)).EntranceRise().Stagger(60),
	)
}

// landingInvitation closes the home page.
func landingInvitation() IsComponent {
	return Div(Motion(Div(
		Motion(H2(Text("Ready to build?"))).TextShimmer().Element().Style(invitationTitleStyle...),
		P(Text("Install gomix, write a page and run it. The quick start takes five minutes.")).Element().Style(heroLeadStyle...),
		Button(Text("Read the quick start"), Icon(LuArrowRight())).AsLink(string(GettingStarted.Path)+"quick-start").VariantSolid().SizeLg(),
	).Element().Style(invitationStyle...)).BackdropSpotlight()).Element().Style(bandStyle...)
}

// landingBand is a band of the home page: a heading, a line under it and
// its content.
func landingBand(title string, lead string, content IsComponent) IsComponent {
	return Section(
		Motion(H2(Text(title))).EntranceRise().Element().Style(bandTitleStyle...),
		Motion(P(Text(lead))).EntranceRise().Delay(80).Element().Style(bandLeadStyle...),
		content,
	).Element().Style(bandStyle...)
}

var (
	heroStyle          = []ApplyProp{BorderB(), BorderColor(TokenEdgeFaint), OverflowHidden()}
	heroInnerStyle     = []ApplyProp{CssFlex(), FlexCol(), ItemsCenter(), TextCenter(), Gap(6), MaxW(240), MxAuto(), Px(6), Pt(24), Pb(20), Md(Pt(32), Pb(28))}
	heroTitleStyle     = []ApplyProp{M(0), Text5xl(), FontExtraBold(), TrackingTight(), LeadingNone(), TextBalance(), Md(Text7xl())}
	heroLeadStyle      = []ApplyProp{M(0), MaxW(160), TextLg(), TextColor(TokenInkSoft), Leading(8), TextPretty(), Md(TextXl())}
	heroActionsStyle   = []ApplyProp{CssFlex(), FlexWrap(), JustifyCenter(), Gap(3)}
	installStyle       = []ApplyProp{CssFlex(), ItemsCenter(), Gap(3), Pl(4), Pr(2), Py(2), RoundedFull(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurface), FontMono(), TextSm(), ShadowSm()}
	installPromptStyle = []ApplyProp{TextColor(TokenPaletteInk), SelectNone()}
	installCodeStyle   = []ApplyProp{BgTransparent(), TextColor(TokenInk)}

	numbersStyle     = []ApplyProp{CssGrid(), GridCols(2), Gap(6), MaxW(screenWidth), MxAuto(), Px(6), Py(14), Md(GridCols(4))}
	numberStyle      = []ApplyProp{TextCenter()}
	numberValueStyle = []ApplyProp{M(0), Text4xl(), FontExtraBold(), TrackingTight(), Md(Text5xl())}
	numberLabelStyle = []ApplyProp{M(0), TextSm(), TextColor(TokenInkSoft), Mt(1)}

	bandStyle      = []ApplyProp{MaxW(screenWidth), MxAuto(), Px(4), Py(16), Md(Px(8), Py(20))}
	bandTitleStyle = []ApplyProp{M(0), Text3xl(), FontBold(), TrackingTight(), TextCenter(), TextBalance(), Md(Text4xl())}
	bandLeadStyle  = []ApplyProp{MaxW(160), MxAuto(), Mt(3), Mb(12), TextLg(), TextColor(TokenInkSoft), TextCenter(), TextPretty()}

	showcaseStyle        = []ApplyProp{CssGrid(), Gap(6), ItemsStretch(), Lg(GridCols(2))}
	windowStyle          = []ApplyProp{CssFlex(), FlexCol(), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft), ShadowLg(), OverflowHidden(), MinW(0)}
	windowTitleStyle     = []ApplyProp{Px(4), Py(2), TextXs(), FontMono(), TextColor(TokenInkFaint), BorderB(), BorderColor(TokenEdgeFaint)}
	showcasePreviewStyle = []ApplyProp{CssFlex(), Grow(), ItemsCenter(), JustifyCenter(), Px(6), Py(12), BgColor(TokenSurface)}
	featureIconStyle     = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), W(10), H(10), RoundedLg(), Mb(2), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft)}

	invitationStyle      = []ApplyProp{CssFlex(), FlexCol(), ItemsCenter(), TextCenter(), Gap(5), Px(6), Py(20), Rounded3xl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft)}
	invitationTitleStyle = []ApplyProp{M(0), Text4xl(), FontExtraBold(), TrackingTight(), Md(Text5xl())}
)
