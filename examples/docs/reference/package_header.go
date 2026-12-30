package reference

import "strconv"

// packageHeader opens a package's page: its name and what it does, the
// import line with a button that copies it, how much it declares, and the
// ways out to the page that teaches it and to its source.
func packageHeader(documented ReferencePackage) []IsElement {
	importLine := `import "` + documented.ImportPath() + `"`
	blocks := []IsElement{
		Headline(documented.Name),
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
		facts.Children(Span(Text(fact)).Element().Style(factStyle...))
	}
	links := Div().Element().Style(linksStyle...)
	if page, found := guidePage(documented); found {
		links.Children(Button(Icon(LuBookOpen()), Text("Read the "+page.Title+" page")).AsLink(string(page.Path())).VariantOutline().SizeSm())
	}
	links.Children(Button(Icon(LuGithub()), Text("Source")).AsLink(packageSource(documented)).VariantGhost().SizeSm())
	return append(blocks, Div(facts, links).Element().Style(factsRowStyle...))
}

// packageFacts counts what a package declares, leaving out the kinds it
// has none of.
func packageFacts(documented ReferencePackage) []string {
	constants := 0
	for _, item := range documented.Items() {
		if item.Kind == DeclarationConstant || item.Kind == DeclarationVariable {
			constants++
		}
	}
	var facts []string
	for _, count := range []struct {
		number      int
		one, plural string
	}{
		{len(documented.Types), "type", "types"},
		{documented.FunctionCount(), "function", "functions"},
		{documented.MethodCount(), "method", "methods"},
		{constants, "constant or variable", "constants and variables"},
	} {
		switch {
		case count.number == 1:
			facts = append(facts, "1 "+count.one)
		case count.number > 1:
			facts = append(facts, strconv.Itoa(count.number)+" "+count.plural)
		}
	}
	return facts
}

var (
	importStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(2), Mt(5), Pl(4), Pr(1.5), Py(1.5), RoundedLg(),
		Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceSoft), MaxWFull(), WFit(),
	}
	importCodeStyle = []ApplyProp{Grow(), MinW(0), FontMono(), TextSm(), TextColor(TokenInk), BgTransparent(), BreakAll()}
	factsRowStyle   = []ApplyProp{CssFlex(), FlexWrap(), ItemsCenter(), JustifyBetween(), Gap(3), Mt(4), Mb(8)}
	factsStyle      = []ApplyProp{CssFlex(), FlexWrap(), Gap(2)}
	factStyle       = []ApplyProp{
		Px(2.5), Py(1), RoundedFull(), TextXs(), FontMedium(), TextColor(TokenInkSoft), BgColor(TokenSurfaceSoft),
		Border(), BorderColor(TokenEdgeFaint), TabularNums(),
	}
	linksStyle = []ApplyProp{CssFlex(), FlexWrap(), Gap(2)}
)
