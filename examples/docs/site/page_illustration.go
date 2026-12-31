package site

// pageIllustration is the picture of a page, beside its title on wide
// screens and above it on narrow ones; nothing when the page has none.
// Its transition name moves it from one page's picture to the next as
// the router swaps pages.
func pageIllustration(address LocationPath) IsComponent {
	tile, found := illustrationOf(address)
	if !found {
		return HtmlFragment()
	}
	return Router(Div(illustration(tile)).Element().Style(pageIllustrationStyle...)).TransitionName("page-illustration")
}

var pageIllustrationStyle = []ApplyProp{
	WFull(), MaxW(80), Mb(6),
	Md(FloatRight(), W(64), Ml(8), Mb(4)),
}
