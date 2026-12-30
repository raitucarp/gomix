package site

// pageIllustration is the picture of a page, beside its title on wide
// screens and above it on narrow ones; nothing when the page has none.
func pageIllustration(address LocationPath) IsComponent {
	tile, found := illustrationOf(address)
	if !found {
		return HtmlFragment()
	}
	return Div(illustration(tile)).Element().Style(pageIllustrationStyle...)
}

var pageIllustrationStyle = []ApplyProp{
	WFull(), MaxW(80), Mb(6), OverflowHidden(), RoundedXl(), Border(), BorderColor(TokenEdgeFaint),
	Md(FloatRight(), W(64), Ml(8), Mb(4)),
}
