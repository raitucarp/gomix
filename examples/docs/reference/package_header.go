package reference

import "strconv"

// packageHeader opens a package's page: its name and what it does, the
// import line with a button that copies it, how much it declares, and the
// ways out to the page that teaches it and to its source.
func packageHeader(documented ReferencePackage) []IsElement {
	importLine := `import "` + documented.ImportPath() + `"`
	blocks := []IsElement{
		Div(largePackageTile(documented, headerTileStyle), Headline(documented.Name)).Element().Style(titleRowStyle...),
	}
	if text := summary(documented); text != "" {
		blocks = append(blocks, Lead(text))
	}
	blocks = append(blocks,
		Div(
			HtmlCode(Text(importLine)).Element().Style(importCodeStyle...),
			Clipboard(importLine, ClipboardTrigger()).SizeXs(),
		).Element().Style(importStyle...),
	)
	facts := Div().Element().Style(factsStyle...)
	for _, fact := range packageFacts(documented) {
		facts.Children(factChip(fact, factStyle))
	}
	links := Div().Element().Style(linksStyle...)
	if page, found := guidePage(documented); found {
		links.Children(Button(Icon(LuBookOpen()), Text("Read the "+page.Title+" page")).AsLink(string(page.Path())).VariantOutline().SizeSm())
	}
	links.Children(Button(Icon(LuGithub()), Text("Source")).AsLink(packageSource(documented)).VariantGhost().SizeSm())
	return append(blocks, Div(facts, links).Element().Style(factsRowStyle...))
}

// packageFact is one count of what a package declares, with the icon of
// its kind.
type packageFact struct {
	kind DeclarationKind
	text string
}

// packageFacts counts what a package declares, leaving out the kinds it
// has none of.
func packageFacts(documented ReferencePackage) []packageFact {
	values := 0
	for _, item := range documented.Items() {
		if item.Kind == DeclarationConstant || item.Kind == DeclarationVariable {
			values++
		}
	}
	var facts []packageFact
	for _, count := range []struct {
		kind        DeclarationKind
		number      int
		one, plural string
	}{
		{DeclarationType, len(documented.Types), "type", "types"},
		{DeclarationFunction, documented.FunctionCount(), "function", "functions"},
		{DeclarationMethod, documented.MethodCount(), "method", "methods"},
		{DeclarationConstant, values, "constant or variable", "constants and variables"},
	} {
		switch {
		case count.number == 1:
			facts = append(facts, packageFact{count.kind, "1 " + count.one})
		case count.number > 1:
			facts = append(facts, packageFact{count.kind, strconv.Itoa(count.number) + " " + count.plural})
		}
	}
	return facts
}

// factChip shows one count with the icon of its kind.
func factChip(fact packageFact, style []ApplyProp) *HtmlElement {
	return Span(
		Span(Icon(kindIcons[fact.kind]()).SizeXs()).Element().Aria("hidden", "true").Element().Style(factIconStyle...),
		Text(fact.text),
	).Element().Style(style...)
}

var (
	importStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2), Mt(5), Pl(4), Pr(1.5), Py(1.5), RoundedLg(),
		Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft), MaxWFull(), WFit(),
	}
	importCodeStyle = []ApplyProp{Grow(), MinW(0), FontMono(), TextSm(), TextColor(TokenInk), BgTransparent(), BreakAll()}
	factsRowStyle   = []ApplyProp{CssFlex(), FlexWrap(), ItemsCenter(), JustifyBetween(), Gap(3), Mt(4), Mb(8)}
	factsStyle      = []ApplyProp{CssFlex(), FlexWrap(), Gap(2)}
	titleRowStyle   = []ApplyProp{CssFlex(), ItemsCenter(), Gap(4)}
	headerTileStyle = []ApplyProp{
		CssFlex(), FlexNone(), ItemsCenter(), JustifyCenter(), W(12), H(12), RoundedXl(),
		TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft), Border(), BorderColor(TokenPaletteEdge),
	}
	factIconStyle = []ApplyProp{CssFlex(), TextColor(TokenPaletteInk)}
	factStyle     = []ApplyProp{
		InlineFlex(), ItemsCenter(), Gap(1.5), Px(2.5), Py(1), RoundedFull(), TextXs(), FontMedium(), TextColor(TokenInkSoft), BgColor(TokenSurfaceSoft),
		Border(), BorderColor(TokenEdgeFaint), TabularNums(),
	}
	linksStyle = []ApplyProp{CssFlex(), FlexWrap(), Gap(2)}
)
