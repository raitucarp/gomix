package markup

import "strings"

// elementCard is one element on the Every element page: its tag, the
// function that makes it and what it is, linking to its page.
func elementCard(element catalogueEntry) *HtmlElement {
	tag := element.Function
	if element.Tag != "" {
		tag = "<" + element.Tag + ">"
	}
	return A(
		Span(Text(tag)).Element().Style(elementTagStyle...),
		Span(Text(element.Function)).Element().Style(elementFunctionStyle...),
		Span(Text(element.Description)).Element().Style(elementDescriptionStyle...),
	).Href("/elements/" + strings.ToLower(element.Function)).Element().Style(elementCardStyle...)
}

// elementCards lays element cards out in as many columns as fit.
func elementCards(entries []catalogueEntry) *HtmlElement {
	grid := Div().Element().Style(elementCardsStyle...)
	for _, element := range entries {
		grid.Children(elementCard(element))
	}
	return grid
}

var (
	elementCardsStyle = []ApplyProp{CssGrid(), GridColsAutoFit(Rem(13)), Gap(3), Mb(4)}
	elementCardStyle  = []ApplyProp{
		CssFlex(), FlexCol(), Gap(1), Px(4), Py(3.5), RoundedXl(), Border(), BorderColor(TokenEdgeFaint), BgColor(TokenSurfaceCard),
		NoUnderline(), TransitionColors(), Hover(BorderColor(TokenPaletteEdge), BgColor(TokenSurfaceSoft)),
		FocusVisible(OutlineSolid(), Outline(ValuePx(2)), OutlineOffset(ValuePx(2)), OutlineColor(TokenHalo)),
	}
	elementTagStyle         = []ApplyProp{FontMono(), TextLg(), FontSemibold(), TextColor(TokenPaletteInk), WrapBreakWord()}
	elementFunctionStyle    = []ApplyProp{FontMono(), TextXs(), TextColor(TokenInkFaint)}
	elementDescriptionStyle = []ApplyProp{Mt(1), TextSm(), TextColor(TokenInkSoft), Leading(5)}
)
