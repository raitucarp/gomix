package site

// sectionLink is a compact link to a section, for a page with no room for
// its gallery card: the section's icon and title, with its summary beside
// them on wider screens.
func sectionLink(section SiteSection) IsComponent {
	return A(
		Span(Icon(sectionIcon(section))).Element().Style(sectionLinkIconStyle...),
		Span(
			Span(Translation(section.Title)).Element().Style(sectionLinkTitleStyle...),
			Span(Translation(section.Summary)).Element().Style(sectionLinkSummaryStyle...),
		).Element().Style(sectionLinkTextStyle...),
	).Href(string(section.Path)).Element().Style(sectionLinkStyle...)
}

var (
	sectionLinkStyle = []ApplyProp{
		CssFlex(), FlexCol(), ItemsCenter(), Gap(2), MinW(0), Px(2), Py(3), RoundedXl(), Border(), BorderColor(TokenEdgeFaint),
		BgColor(TokenSurface), TextColor(TokenInk), NoUnderline(), Hover(BorderColor(TokenPaletteEdge)),
		Md(FlexRow(), ItemsStart(), Gap(4), Px(5), Py(4)),
	}
	sectionLinkIconStyle    = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), W(10), H(10), ShrinkBy(Number(0)), RoundedLg(), BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk)}
	sectionLinkTextStyle    = []ApplyProp{CssFlex(), FlexCol(), Gap(1), MinW(0), TextCenter(), Md(TextLeft())}
	sectionLinkTitleStyle   = []ApplyProp{TextSm(), FontSemibold(), Md(TextBase())}
	sectionLinkSummaryStyle = []ApplyProp{Hidden(), TextSm(), TextColor(TokenInkSoft), Md(Block(), LineClamp(2))}
)
