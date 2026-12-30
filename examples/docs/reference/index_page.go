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
	for _, group := range []string{"Core packages", "Components", "Addons"} {
		grid := Div().Element().Style(cardGridStyle...)
		count := 0
		for _, documented := range packages {
			if packageGroup(documented.Slug()) != group {
				continue
			}
			grid.Children(packageCard(documented))
			count++
		}
		blocks = append(blocks, Subheading(group+" ("+strconv.Itoa(count)+")"), grid)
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
	card := A(
		Span(Text(name)).Element().Style(cardNameStyle...),
		Span(Text(summary(documented))).Element().Style(cardSummaryStyle...),
		Span(Text(strings.Join(packageFacts(documented), " · "))).Element().Style(cardFactsStyle...),
	).Href("/reference/" + documented.Slug() + "/").Element().Style(cardStyle...)
	return card
}

var (
	cardGridStyle = []ApplyProp{CssGrid(), GridCols(1), Md(GridCols(2)), Gap(3), Mb(10)}
	cardStyle     = []ApplyProp{
		CssFlex(), FlexCol(), Gap(1.5), CssP(4), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceCard),
		NoUnderline(), TransitionColors(), Hover(BorderColor(TokenPaletteEdge), BgColor(TokenSurfaceSoft)),
		FocusVisible(OutlineSolid(), Outline(ValuePx(2)), OutlineOffset(ValuePx(2)), OutlineColor(TokenHalo)),
	}
	cardNameStyle    = []ApplyProp{FontMono(), FontSemibold(), TextColor(TokenInk), WrapBreakWord()}
	cardSummaryStyle = []ApplyProp{TextSm(), TextColor(TokenInkSoft), Leading(6), LineClamp(3)}
	cardFactsStyle   = []ApplyProp{MtAuto(), Pt(1), TextXs(), TextColor(TokenInkFaint), TabularNums()}
)
