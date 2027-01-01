package reference

import (
	"strconv"
	"strings"
)

// index lists every package as a card, grouped as the sidebar groups
// them: the core packages, then the components, then the addons.
func index() IsComponent {
	blocks := []IsElement{
		Headline("Reference"),
		Lead("Every public gomix package, generated from the Go source when the site is built, so it always matches the code."),
	}
	for _, group := range []*PageGroup{CorePackagesGroup, ComponentsGroup, AddonsGroup} {
		grid := Div().Element().Style(cardGridStyle...)
		count := 0
		for _, documented := range packages {
			if packageGroup(documented.Slug()) != group {
				continue
			}
			grid.Children(packageCard(documented))
			count++
		}
		blocks = append(blocks, Subheading(group.Title.String()+" ("+strconv.Itoa(count)+")"), grid)
	}
	return Content(blocks...)
}

// packageCard is one package on the index: its name, linked to its page,
// what it does and how much it declares.
func packageCard(documented ReferencePackage) *HtmlElement {
	name := documented.Slug()
	if group, rest, found := strings.Cut(name, "/"); found && group != "" {
		name = rest
	}
	facts := Span().Element().Style(cardFactsStyle...)
	for _, fact := range packageFacts(documented) {
		facts.Children(factChip(fact, cardFactStyle))
	}
	return A(
		Span(packageTile(documented, cardTileStyle), Span(Text(name)).Element().Style(cardNameStyle...)).Element().Style(cardHeadStyle...),
		Span(Text(summary(documented))).Element().Style(cardSummaryStyle...),
		facts,
	).Href("/reference/" + documented.Slug() + "/").Element().Style(cardStyle...)
}

var (
	cardGridStyle = []ApplyProp{CssGrid(), GridCols(1), Md(GridCols(2)), Gap(3), Mb(10)}
	cardStyle     = []ApplyProp{
		CssFlex(), FlexCol(), Gap(1.5), CssP(4), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceCard),
		NoUnderline(), TransitionColors(), Hover(BorderColor(TokenPaletteEdge), BgColor(TokenSurfaceSoft)),
		FocusVisible(OutlineSolid(), Outline(ValuePx(2)), OutlineOffset(ValuePx(2)), OutlineColor(TokenHalo)),
	}
	cardHeadStyle = []ApplyProp{CssFlex(), ItemsCenter(), Gap(3)}
	cardTileStyle = []ApplyProp{
		CssFlex(), FlexNone(), ItemsCenter(), JustifyCenter(), W(9), H(9), RoundedLg(),
		TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft),
	}
	cardNameStyle    = []ApplyProp{MinW(0), FontMono(), FontSemibold(), TextColor(TokenInk), WrapBreakWord()}
	cardSummaryStyle = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Leading(6), LineClamp(3)}
	cardFactsStyle   = []ApplyProp{CssFlex(), FlexWrap(), GapX(3), GapY(1), MtAuto(), Pt(2)}
	cardFactStyle    = []ApplyProp{InlineFlex(), ItemsCenter(), Gap(1), TextXs(), TextColor(TokenInkSoft), TabularNums()}
)
